package models

import (
    "crypto/rand"
    "database/sql"
    "encoding/hex"
    "errors"
    "strings"
    "time"
)

// PayMethod is a way to pay online.
type PayMethod struct {
    Value string
    Label string
}

var PayMethods = []PayMethod{
    {"bkash", "bKash"}, {"nagad", "Nagad"}, {"rocket", "Rocket"}, {"card", "Debit or credit card"},
}

func PayMethodLabel(value string) string {
    for _, m := range PayMethods {
        if m.Value == value {
            return m.Label
        }
    }
    return value
}

func ValidPayMethod(value string) bool {
    for _, m := range PayMethods {
        if m.Value == value {
            return true
        }
    }
    return false
}

// Gateway is the company that really moves the money (bKash, SSLCommerz, a bank...). The school
// website only talks to this small interface, so the practice gateway below can be swapped for a
// real one by writing one new type with the same two methods.
type Gateway interface {
    Name() string
    // Charge asks the provider to take the money and returns the provider's reference number.
    Charge(amount Money, method string) (reference string, err error)
}

// DemoGateway is a practice gateway: it pretends every payment works and moves no money.
type DemoGateway struct{}

func (DemoGateway) Name() string { return "demo" }

func (DemoGateway) Charge(amount Money, method string) (string, error) {
    buf := make([]byte, 5)
    if _, err := rand.Read(buf); err != nil {
        return "", err
    }
    return "DEMO-" + strings.ToUpper(hex.EncodeToString(buf)), nil
}

var ErrNothingDue = errors.New("this bill is already paid")

// PayOnline takes an online payment for a bill: the gateway charges, then the payment is added to
// the fee records (so the receipt, the balance and the dues report all update by themselves).
// It returns the new payment's ID and the gateway's reference.
func PayOnline(db *sql.DB, gw Gateway, chargeID, userID int, amount Money, method string) (int, string, error) {
    charge, err := GetCharge(db, chargeID)
    if err != nil {
        return 0, "", err
    }
    if charge.Due <= 0 {
        return 0, "", ErrNothingDue
    }
    if amount <= 0 || amount > charge.Due {
        return 0, "", ErrOverpay
    }

    ref, err := gw.Charge(amount, method)
    if err != nil {
        db.Exec(`INSERT INTO online_payments (charge_id, user_id, provider, method, amount, reference, status, at)
            VALUES (?, ?, ?, ?, ?, '', 'failed', ?)`, chargeID, nullInt(userID), gw.Name(), method, int64(amount), time.Now().Unix())
        return 0, "", err
    }

    note := "Online via " + PayMethodLabel(method) + ", reference " + ref
    if gw.Name() == "demo" {
        note += " (demo gateway, no real money)"
    }
    // the fee records only know cash, bank, mobile and other: a card is a bank payment, the rest are mobile banking
    recordedAs := "mobile"
    if method == "card" {
        recordedAs = "bank"
    }
    if err := AddPayment(db, chargeID, amount, time.Now().Format("2006-01-02"), recordedAs, note); err != nil {
        return 0, "", err
    }
    var paymentID int
    if err := db.QueryRow("SELECT MAX(id) FROM payments WHERE charge_id = ?", chargeID).Scan(&paymentID); err != nil {
        return 0, "", err
    }
    _, err = db.Exec(`INSERT INTO online_payments (charge_id, payment_id, user_id, provider, method, amount, reference, status, at)
        VALUES (?, ?, ?, ?, ?, ?, ?, 'paid', ?)`, chargeID, paymentID, nullInt(userID), gw.Name(), method, int64(amount), ref, time.Now().Unix())
    return paymentID, ref, err
}

// OnlinePaymentRow is one line of the online payments report.
type OnlinePaymentRow struct {
    ID        int
    At        time.Time
    Student   string
    Class     string
    Fee       string
    Amount    Money
    Method    string
    Reference string
    PaidBy    string
    Provider  string
    Status    string
    PaymentID int
}

func (r OnlinePaymentRow) When() string { return r.At.Local().Format("2 Jan 2006, 15:04") }

func (r OnlinePaymentRow) MethodLabel() string { return PayMethodLabel(r.Method) }

// ListOnlinePayments returns the online payments (newest first), optionally between two dates
// (YYYY-MM-DD, inclusive) and for one method, together with the total of the successful ones.
func ListOnlinePayments(db *sql.DB, from, to, method string) ([]OnlinePaymentRow, Money, error) {
    query := `SELECT o.id, o.at, s.name, COALESCE(c.name, ''), f.name, o.amount, o.method, o.reference,
            COALESCE(u.username, ''), o.provider, o.status, COALESCE(o.payment_id, 0)
        FROM online_payments o
        JOIN charges ch ON ch.id = o.charge_id
        JOIN students s ON s.id = ch.student_id
        JOIN fees f ON f.id = ch.fee_id
        LEFT JOIN classes c ON c.id = s.class_id
        LEFT JOIN users u ON u.id = o.user_id
        WHERE 1 = 1`
    var args []any
    if t, err := time.ParseInLocation("2006-01-02", from, time.Local); err == nil {
        query += " AND o.at >= ?"
        args = append(args, t.Unix())
    }
    if t, err := time.ParseInLocation("2006-01-02", to, time.Local); err == nil {
        query += " AND o.at < ?"
        args = append(args, t.AddDate(0, 0, 1).Unix())
    }
    if ValidPayMethod(method) {
        query += " AND o.method = ?"
        args = append(args, method)
    }
    query += " ORDER BY o.at DESC, o.id DESC LIMIT 1000"

    rows, err := db.Query(query, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()

    var list []OnlinePaymentRow
    var total Money
    for rows.Next() {
        var r OnlinePaymentRow
        var amount, secs int64
        if err := rows.Scan(&r.ID, &secs, &r.Student, &r.Class, &r.Fee, &amount, &r.Method, &r.Reference, &r.PaidBy, &r.Provider, &r.Status, &r.PaymentID); err != nil {
            return nil, 0, err
        }
        r.At, r.Amount = time.Unix(secs, 0), Money(amount)
        if r.Status == "paid" {
            total += r.Amount
        }
        list = append(list, r)
    }
    return list, total, rows.Err()
}
