package handlers

import (
    "errors"
    "net/http"

    "github.com/Perseuz43/webtech_project_irfan_rajit/models"
)

type DemoPageData struct {
    Possible bool
    Done     bool
    Password string
    Teacher  string
    Student  string
    Parent   string
}

func (a *App) renderDemo(w http.ResponseWriter, r *http.Request, status int, msg string, done bool) {
    possible, err := models.DemoPossible(a.DB)
    if err != nil {
        a.serverError(w, err)
        return
    }
    a.render(w, r, "demo", status, PageData{Title: "Demo data", Error: msg, Data: DemoPageData{
        Possible: possible, Done: done, Password: models.DemoPassword,
        Teacher: "rafiqul.islam", Student: "rahim.uddin", Parent: "p.karim.uddin",
    }})
}

func (a *App) DemoPage(w http.ResponseWriter, r *http.Request) {
    a.renderDemo(w, r, http.StatusOK, "", false)
}

func (a *App) DemoLoad(w http.ResponseWriter, r *http.Request) {
    err := models.SeedDemo(a.DB)
    if errors.Is(err, models.ErrDemoNotEmpty) {
        a.renderDemo(w, r, http.StatusConflict, "Demo data can only be loaded into an empty school. Nothing was added.", false)
        return
    }
    if err != nil {
        a.serverError(w, err)
        return
    }
    a.renderDemo(w, r, http.StatusOK, "", true)
}
