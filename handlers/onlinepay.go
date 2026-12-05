package handlers

import (
    "errors"
    "net/http"
    "strconv"
    "strings"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

// gateway is the payment provider in use. It is the practice gateway; to take real payments,
// write another type that implements models.Gateway and put it here.
var gateway models.Gateway = models.DemoGateway{}

type PayPageData struct {
    Charge  *models.ChargeRow
    Methods []models.PayMethod
    Method  string
    Amount  string
    Demo    bool
    Back    string
}

// chargeForPayer finds the bill in the address and checks it belongs to the person paying:
// a student's own bill, or the bill of one of a parent's children. Anyone else gets "not found".
func (a *App) chargeForPayer(w http.ResponseWriter, r *http.Request) (*models.ChargeRow, string, bool) {
    id, ok := pathInt(r, "id")
    if !ok {
        a.NotFound(w, r)
        return nil, "", false
    }
    charge, err := models.GetCharge(a.DB, id)
    if errors.Is(err, models.ErrNotFound) {
        a.NotFound(w, r)
        return nil, "", false
    }
    if err != nil {
        a.serverError(w, err)
        return nil, "", false
    }
    u := a.currentUser(r)
    switch u.Role {
    case "student":
        s, err := models.GetStudentByUserID(a.DB, u.ID)
        if err == nil && s.ID == charge.StudentID {
            return charge, "/my-fees", true
        }
    case "parent":
        p, err := models.GetParentByUserID(a.DB, u.ID)
        if err == nil {
            if linked, err := models.ParentHasChild(a.DB, p.ID, charge.StudentID); err == nil && linked {
                return charge, "/children/" + strconv.Itoa(charge.StudentID) + "/fees", true
            }
        }
    }
    a.NotFound(w, r)
    return nil, "", false
}

func (a *App) renderPay(w http.ResponseWriter, r *http.Request, status int, charge *models.ChargeRow, back, method, amount, msg string) {
    if method == "" {
        method = models.PayMethods[0].Value
    }
    if amount == "" {
        amount = strconv.FormatInt(int64(charge.Due), 10)
    }
    a.render(w, r, "pay", status, PageData{Title: "Pay online", Error: msg, Data: PayPageData{
        Charge: charge, Methods: models.PayMethods, Method: method, Amount: amount, Demo: gateway.Name() == "demo", Back: back,
    }})
}

func (a *App) PayPage(w http.ResponseWriter, r *http.Request) {
    if charge, back, ok := a.chargeForPayer(w, r); ok {
        a.renderPay(w, r, http.StatusOK, charge, back, "", "", "")
    }
}

func (a *App) PaySubmit(w http.ResponseWriter, r *http.Request) {
    charge, back, ok := a.chargeForPayer(w, r)
    if !ok {
        return
    }
    method := r.PostFormValue("method")
    amountText := strings.TrimSpace(r.PostFormValue("amount"))
    fail := func(status int, msg string) { a.renderPay(w, r, status, charge, back, method, amountText, msg) }

    if !models.ValidPayMethod(method) {
        fail(http.StatusBadRequest, "Please choose how you want to pay")
        return
    }
    n, err := strconv.ParseInt(strings.ReplaceAll(amountText, ",", ""), 10, 64)
    if err != nil || n <= 0 {
        fail(http.StatusBadRequest, "Please enter an amount greater than zero")
        return
    }
    if charge.Due <= 0 {
        fail(http.StatusConflict, "This bill is already paid in full")
        return
    }
    if models.Money(n) > charge.Due {
        fail(http.StatusBadRequest, "You cannot pay more than the balance of "+charge.Due.String())
        return
    }

    if _, _, err := models.PayOnline(a.DB, gateway, charge.ID, a.currentUser(r).ID, models.Money(n), method); err != nil {
        switch {
        case errors.Is(err, models.ErrNothingDue):
            fail(http.StatusConflict, "This bill is already paid in full")
        case errors.Is(err, models.ErrOverpay):
            fail(http.StatusBadRequest, "That is more than the balance. Please check the amount")
        default:
            a.serverError(w, err)
        }
        return
    }
    http.Redirect(w, r, back+"?paid=1", http.StatusSeeOther)
}
