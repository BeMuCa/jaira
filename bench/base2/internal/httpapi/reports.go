package httpapi

import (
	"errors"
	"net/http"

	"toolshed/internal/config"
	"toolshed/internal/model"
	"toolshed/internal/report"
)

func (a *API) overdueReport(w http.ResponseWriter, r *http.Request, who config.Token) error {
	rep := a.reporter().Overdue()
	if !seesPersonal(who) {
		rep = rep.Public()
	}
	return writeReport(w, r, "overdue", rep)
}

func (a *API) revenueReport(w http.ResponseWriter, r *http.Request, _ config.Token) error {
	period, err := periodOf(r)
	if err != nil {
		return err
	}
	return writeReport(w, r, "revenue", a.reporter().Revenue(period))
}

func (a *API) usageReport(w http.ResponseWriter, r *http.Request, _ config.Token) error {
	period, err := periodOf(r)
	if err != nil {
		return err
	}
	rep, err := a.reporter().Usage(period)
	if err != nil {
		return err
	}
	return writeReport(w, r, "usage", rep)
}

func (a *API) reporter() *report.Reporter {
	return report.New(a.store, a.cfg.Location(), a.desk.Today())
}

func periodOf(r *http.Request) (report.Period, error) {
	p := query(r)
	period, err := report.ParsePeriod(p.text("from"), p.text("to"))
	if err != nil {
		var bound *model.FieldError
		errors.As(err, &bound)
		return period, badQuery(bound.Field, err.Error())
	}
	return period, nil
}

// writeReport writes rep as JSON or, on request, as a CSV file called name.
func writeReport(w http.ResponseWriter, r *http.Request, name string, rep report.Report) error {
	p := query(r)
	format := p.oneOf("format", "json", "csv")
	if p.err != nil {
		return p.err
	}
	if format != "csv" {
		writeJSON(w, http.StatusOK, rep)
		return nil
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`.csv"`)
	return report.Write(w, report.CSV, rep)
}
