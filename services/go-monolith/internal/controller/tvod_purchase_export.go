package controller

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/maxxpixels/go-monolith/internal/domain/repositories"
)

var tvodReportZone = time.FixedZone("IST", 5*60*60+30*60)
var errTVODReportTooLarge = errors.New("TVOD report exceeds the Excel sheet row limit")

func tvodPurchaseFilter(r *http.Request, requireDates bool) (repositories.TVODPurchaseFilter, error) {
	q := r.URL.Query()
	filter := repositories.TVODPurchaseFilter{
		Title:           strings.TrimSpace(q.Get("title")),
		Search:          strings.TrimSpace(q.Get("search")),
		ProductionHouse: strings.TrimSpace(q.Get("productionHouse")),
		ProducerName:    strings.TrimSpace(q.Get("producerName")),
	}
	from, to := q.Get("from"), q.Get("to")
	if requireDates && (from == "" || to == "") {
		return filter, errors.New("Select both From and To dates to download Excel.")
	}
	if from != "" {
		date, err := time.ParseInLocation(time.DateOnly, from, tvodReportZone)
		if err != nil {
			return filter, errors.New("Invalid From date.")
		}
		filter.From = date.UTC()
	}
	if to != "" {
		date, err := time.ParseInLocation(time.DateOnly, to, tvodReportZone)
		if err != nil {
			return filter, errors.New("Invalid To date.")
		}
		filter.Before = date.AddDate(0, 0, 1).UTC()
	}
	if !filter.From.IsZero() && !filter.Before.IsZero() && !filter.Before.After(filter.From) {
		return filter, errors.New("To date must be on or after From date.")
	}
	return filter, nil
}

func (c *CommerceController) downloadTVODPurchases(w http.ResponseWriter, r *http.Request, filter repositories.TVODPurchaseFilter) {
	file, err := os.CreateTemp("", "tvod-purchases-*.xlsx")
	if err != nil {
		WriteServiceError(w, err)
		return
	}
	defer os.Remove(file.Name())
	defer file.Close()

	err = writeTVODWorkbook(file, func(visit func(repositories.TVODPurchaseExportRow) error) error {
		return c.svc.VisitAdminTVODPurchases(r.Context(), filter, visit)
	})
	if errors.Is(err, errTVODReportTooLarge) {
		WriteErrorJSON(w, http.StatusUnprocessableEntity, "This date range exceeds Excel's row limit. Select a shorter range.")
		return
	}
	if err == nil {
		_, err = file.Seek(0, io.SeekStart)
	}
	if err != nil {
		WriteServiceError(w, err)
		return
	}

	filename := fmt.Sprintf("tvod-purchases-%s-to-%s.xlsx",
		filter.From.In(tvodReportZone).Format(time.DateOnly),
		filter.Before.In(tvodReportZone).AddDate(0, 0, -1).Format(time.DateOnly))
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, filename, time.Time{}, file)
}

// writeTVODWorkbook streams a single Excel sheet without loading all purchases in memory.
func writeTVODWorkbook(dst io.Writer, visitRows func(func(repositories.TVODPurchaseExportRow) error) error) error {
	workbook := zip.NewWriter(dst)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="TVOD Purchases" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
	}
	for _, part := range parts {
		w, err := workbook.Create(part.name)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(w, part.body); err != nil {
			return err
		}
	}
	sheet, err := workbook.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return err
	}
	if _, err := io.WriteString(sheet, `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="2" width="15" customWidth="1"/><col min="3" max="3" width="32" customWidth="1"/><col min="5" max="6" width="30" customWidth="1"/><col min="7" max="8" width="24" customWidth="1"/><col min="12" max="13" width="28" customWidth="1"/></cols><sheetData>`); err != nil {
		return err
	}
	count := 0
	writeRow := func(cells []string, amount *float64) error {
		count++
		if count > 1048576 {
			return errTVODReportTooLarge
		}
		var row strings.Builder
		fmt.Fprintf(&row, `<row r="%d">`, count)
		for i, cell := range cells {
			ref := string(rune('A'+i)) + strconv.Itoa(count)
			if i == 8 && amount != nil {
				fmt.Fprintf(&row, `<c r="%s"><v>%s</v></c>`, ref, strconv.FormatFloat(*amount, 'f', 2, 64))
				continue
			}
			fmt.Fprintf(&row, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">`, ref)
			_ = xml.EscapeText(&row, []byte(cell))
			row.WriteString("</t></is></c>")
		}
		row.WriteString("</row>")
		_, err := io.WriteString(sheet, row.String())
		return err
	}
	if err := writeRow([]string{"Purchase ID", "Content ID", "Title", "Buyer ID", "Buyer", "Email",
		"Purchased (IST)", "Expires (IST)", "Amount Paid", "Currency", "Status", "Production House", "Producer Name"}, nil); err != nil {
		return err
	}
	formatDate := func(value *time.Time) string {
		if value == nil {
			return ""
		}
		return value.In(tvodReportZone).Format(time.DateTime)
	}
	if err := visitRows(func(p repositories.TVODPurchaseExportRow) error {
		return writeRow([]string{strconv.FormatInt(p.ID, 10), strconv.FormatInt(p.ContentID, 10), p.ContentTitle,
			strconv.FormatInt(p.UserID, 10), p.UserName, p.UserEmail, formatDate(p.PurchasedAt), formatDate(p.ExpiresAt),
			"", p.Currency, p.Status, p.ProductionHouse, p.ProducerName}, p.AmountPaid)
	}); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(sheet, `</sheetData><autoFilter ref="A1:M%d"/></worksheet>`, count); err != nil {
		return err
	}
	return workbook.Close()
}
