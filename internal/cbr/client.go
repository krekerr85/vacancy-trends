package cbr

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hhru-parser/internal/storage/postgres"
)

// FetchDailyRates loads USD/EUR to RUB for date from Central Bank of Russia.
func FetchDailyRates(ctx context.Context, date time.Time, store *postgres.Store) error {
	d := date.UTC().Truncate(24 * time.Hour)
	// https://www.cbr.ru/scripts/XML_daily.asp?date_req=DD/MM/YYYY
	ds := d.Format("02/01/2006")
	url := "https://www.cbr.ru/scripts/XML_daily.asp?date_req=" + ds
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("cbr: status %d: %s", resp.StatusCode, string(b))
	}
	var doc struct {
		XMLName xml.Name `xml:"ValCurs"`
		Date    string   `xml:"Date,attr"`
		Vals    []struct {
			ID       string `xml:"ID,attr"`
			NumCode  string `xml:"NumCode"`
			CharCode string `xml:"CharCode"`
			Nominal  int    `xml:"Nominal"`
			Name     string `xml:"Name"`
			Value    string `xml:"Value"`
		} `xml:"Valute"`
	}
	dec := xml.NewDecoder(resp.Body)
	if err := dec.Decode(&doc); err != nil {
		return err
	}
	for _, v := range doc.Vals {
		code := strings.TrimSpace(v.CharCode)
		if code != "USD" && code != "EUR" {
			continue
		}
		valStr := strings.ReplaceAll(strings.TrimSpace(v.Value), ",", ".")
		rate, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			continue
		}
		nom := float64(v.Nominal)
		if nom <= 0 {
			nom = 1
		}
		rubPerUnit := rate / nom // rate is RUB per nominal units
		if err := store.UpsertCurrencyRate(ctx, d, code, rubPerUnit); err != nil {
			return err
		}
	}
	return store.UpsertCurrencyRate(ctx, d, "RUB", 1)
}
