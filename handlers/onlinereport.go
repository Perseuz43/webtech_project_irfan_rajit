package handlers

import (
    "html/template"
    "net/http"
    "net/url"
    "strconv"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

type OnlineReportData struct {
    Rows     []models.OnlinePaymentRow
    Total    models.Money
    From, To string
    Method   string
    Methods  []models.PayMethod
    Query    string
    QueryURL template.URL
}

func onlineFilter(r *http.Request) (from, to, method string) {
    q := r.URL.Query()
    from, to = validDate(q.Get("from")), validDate(q.Get("to"))
    if models.ValidPayMethod(q.Get("method")) {
        method = q.Get("method")
    }
    return
}

// OnlinePaymentsPage lists the payments made through the website, with filters and a total.
func (a *App) OnlinePaymentsPage(w http.ResponseWriter, r *http.Request) {
    from, to, method := onlineFilter(r)
    rows, total, err := models.ListOnlinePayments(a.DB, from, to, method)
    if err != nil {
        a.serverError(w, err)
        return
    }
    p := url.Values{}
    for k, v := range map[string]string{"from": from, "to": to, "method": method} {
        if v != "" {
            p.Set(k, v)
        }
    }
    a.render(w, r, "online_payments", http.StatusOK, PageData{Title: "Online payments", Data: OnlineReportData{
        Rows: rows, Total: total, From: from, To: to, Method: method, Methods: models.PayMethods,
        Query: p.Encode(), QueryURL: template.URL(p.Encode()),
    }})
}

// OnlinePaymentsExport downloads the same list as a CSV file.
func (a *App) OnlinePaymentsExport(w http.ResponseWriter, r *http.Request) {
    from, to, method := onlineFilter(r)
    rows, _, err := models.ListOnlinePayments(a.DB, from, to, method)
    if err != nil {
        a.serverError(w, err)
        return
    }
    out := make([][]string, 0, len(rows))
    for _, x := range rows {
        out = append(out, []string{x.At.Local().Format("2006-01-02 15:04:05"), x.Student, x.Class, x.Fee,
            strconv.FormatInt(int64(x.Amount), 10), x.MethodLabel(), x.Reference, x.PaidBy, x.Status, x.Provider})
    }
    sendCSV(w, "online-payments", []string{"when", "student", "class", "fee", "amount", "method", "reference", "paid by", "status", "gateway"}, out)
}
