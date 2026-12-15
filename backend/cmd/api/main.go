package main

import (
	_ "embed"
	"log"
	"net/http"
	"time"

	"github.com/EzequielN24/PartSync/backend/internal/database"
	"github.com/EzequielN24/PartSync/backend/internal/excel"
	"github.com/EzequielN24/PartSync/backend/internal/handler"
	"github.com/EzequielN24/PartSync/backend/internal/repository"
	"github.com/EzequielN24/PartSync/backend/internal/service"
)

/*go:embed dist
var distFS embed.FS*/

func main() {
	db, err := database.DBConnection()
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewRepuestoRepository(db)

	parsers := map[string]excel.Parser{
		"EMSF":                  excel.NewEMSFParser(),
		"JUNTAS PAMPA":          excel.NewJuntasPampaParser(),
		"DISTRIBUIDORA VIP":     excel.NewDistribuidoraVipParser(),
		"RIVALTA":               excel.NewRivaltaParser(),
		"PESARO":                excel.NewPesaroParser(),
		"RG FRENOS":             excel.NewRgFrenosParser(),
		"SP":                    excel.NewSPParser(),
		"MERCOSIL":              excel.NewMercosilParser(),
		"KORPER":                excel.NewKorperParser(),
		"TODO BUJE - BUJES":     excel.NewTodoBujeBujesParser(),
		"TODO BUJE - CHIPI":     excel.NewTodoBujeChipiParser(),
		"TODO BUJE - CRV":       excel.NewTodoBujeCRVParser(),
		"TODO BUJE - ELASTICOS": excel.NewTodoBujeElasticosParser(),
		"TODO BUJE - FEY":       excel.NewTodoBujeFeyParser(),
		"TODO BUJE - FUNDICION": excel.NewTodoBujeFundicionParser(),
		"TODO BUJE - PULMONES":  excel.NewTodoBujePulmonesParser(),
		"TODO BUJE - RIVERTEC":  excel.NewTodoBujeRivertecParser(),
		"HP TRUCKS":             excel.NewHpTrucksParser(),
		"BMR":                   excel.NewBMRParser(),
	}

	svc := service.NewRepuestoService(repo, parsers)
	h := handler.NewRepuestoHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	/*
		subFS, err := fs.Sub(distFS, "dist")
		if err != nil {
			log.Fatal(err)
		}
		mux.Handle("/", http.FileServer(http.FS(subFS)))
	*/
	log.Println("Servidor escuchando en http://localhost:8080")
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler.WithCORS(mux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
