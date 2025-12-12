package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/labstack/echo/v4"
)

type Layanan struct {
	Nama string `json:"nama"`
	Link string `json:"link"`
}

type Item struct {
	No    string `json:"no"`
	Jenis string `json:"jenis"`
	Tarif string `json:"tarif"`
}

type Kategori struct {
	Judul string `json:"judul"`
	Data  []Item `json:"data"`
}

type HasilScrape struct {
	Layanan  string     `json:"layanan"`
	Link     string     `json:"link"`
	Kategori []Kategori `json:"kategori"`
}

// ====================================================================
// SCRAPE LIST LAYANAN
// ====================================================================
func ScrapeListLayanan() ([]Layanan, error) {

	url := "https://rsudrslamet.garutkab.go.id/index.php/informasi-publik"

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	doc, _ := goquery.NewDocumentFromReader(res.Body)

	var list []Layanan

	doc.Find(".ccm-block-feature-link-text").Each(func(i int, s *goquery.Selection) {

		nama := strings.TrimSpace(s.Find("h4, h5").Text())
		link, _ := s.Find("a").Attr("href")

		if nama != "" && link != "" {
			list = append(list, Layanan{
				Nama: nama,
				Link: link,
			})
		}
	})

	return list, nil
}

// ====================================================================
// SCRAPE DETAIL LAYANAN
// ====================================================================
func ScrapeDetail(layanan Layanan) (HasilScrape, error) {

	req, _ := http.NewRequest("GET", layanan.Link, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return HasilScrape{}, err
	}
	defer res.Body.Close()

	doc, _ := goquery.NewDocumentFromReader(res.Body)

	result := HasilScrape{
		Layanan:  layanan.Nama,
		Link:     layanan.Link,
		Kategori: []Kategori{},
	}

	// Loop setiap accordion item
	doc.Find(".accordion-item").Each(func(i int, s *goquery.Selection) {

		judul := strings.TrimSpace(s.Find(".accordion-button").Text())
		kategori := Kategori{Judul: judul, Data: []Item{}}

		// Loop table di dalam accordion
		s.Find("table").Each(func(ti int, tbl *goquery.Selection) {

			tbl.Find("tr").Each(func(ri int, tr *goquery.Selection) {

				tds := tr.Find("td")
				if tds.Length() == 0 {
					return
				}

				no := strings.TrimSpace(tds.Eq(0).Text())
				jenis := strings.TrimSpace(tds.Eq(1).Text())

				tarif := ""
				if tds.Length() > 2 {
					tarif = strings.TrimSpace(tds.Eq(tds.Length() - 1).Text())
				}

				// skip header
				if strings.Contains(strings.ToLower(no), "no") {
					return
				}

				// skip empty
				if no == "" && jenis == "" {
					return
				}

				kategori.Data = append(kategori.Data, Item{
					No:    no,
					Jenis: jenis,
					Tarif: tarif,
				})
			})
		})

		if len(kategori.Data) > 0 {
			result.Kategori = append(result.Kategori, kategori)
		}
	})

	return result, nil
}

// ====================================================================
// MAIN + ECHO ROUTES
// ====================================================================
func main() {
	e := echo.New()

	// ---------------------------
	// LIST LAYANAN
	// ---------------------------
	e.GET("/scrape/layanan", func(c echo.Context) error {
		data, err := ScrapeListLayanan()
		if err != nil {
			return c.JSON(500, map[string]string{"error": err.Error()})
		}
		return c.JSON(200, data)
	})

	// ---------------------------
	// DETAIL SEMUA LAYANAN
	// ---------------------------
	e.GET("/scrape/detail", func(c echo.Context) error {

		list, err := ScrapeListLayanan()
		if err != nil {
			return c.JSON(500, map[string]string{"error": err.Error()})
		}

		var hasil []HasilScrape

		for _, lv := range list {
			fmt.Println("Scraping detail:", lv.Nama)
			data, err := ScrapeDetail(lv)
			if err != nil {
				log.Println("Error:", err)
				continue
			}
			hasil = append(hasil, data)
		}

		return c.JSON(200, hasil)
	})

	// ---------------------------
	// SCRAPE DETAIL SATU LAYANAN
	// ?url=...
	// ---------------------------
	e.GET("/scrape/detail-one", func(c echo.Context) error {

		nama := c.QueryParam("nama")
		link := c.QueryParam("url")

		if link == "" {
			return c.JSON(400, map[string]string{"error": "parameter url wajib"})
		}

		obj := Layanan{Nama: nama, Link: link}

		data, err := ScrapeDetail(obj)
		if err != nil {
			return c.JSON(500, map[string]string{"error": err.Error()})
		}

		return c.JSON(200, data)
	})

	e.Start(":8080")
}
