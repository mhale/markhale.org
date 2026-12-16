package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"text/template"
)

const maxTLSReportSize = 1 << 20

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.WriteHeader(http.StatusOK)

	uuid := GenerateUUIDv7()
	t := template.Must(template.New("index").Parse(indexHTML))
	if err := t.Execute(w, uuid); err != nil {
		log.Printf("render index: %v", err)
	}
}

func styleHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	writeResponse(w, styleCSS)
}

// For mta-sts.txt format and values, see:
// https://datatracker.ietf.org/doc/html/rfc8461#section-3.2 and
// https://www.rfc-editor.org/errata_search.php?rfc=8461&rec_status=0
func mtaSTSHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	writeResponse(w, mtaSTSPolicy)
}

func cvHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	writeResponse(w, cvHTML)
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.WriteHeader(http.StatusOK)
	writeResponse(w, faviconSVG)
}

func robotsTXTHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	writeResponse(w, robotsTXT)
}

func tlsReportsHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxTLSReportSize)
	submission, err := io.ReadAll(r.Body)
	log.Printf("TLS report submission=%q err=%v", string(submission), err)
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			http.Error(w, "TLS report too large", http.StatusRequestEntityTooLarge)
			logHit(r, http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Unable to read TLS report", http.StatusBadRequest)
		logHit(r, http.StatusBadRequest)
		return
	}

	if !json.Valid(submission) {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		logHit(r, http.StatusBadRequest)
		return
	}

	log.Printf("TLS report client=%q host=%q body=%q",
		getClientIP(r), r.Host, string(submission))

	w.WriteHeader(http.StatusOK)
	writeResponse(w, "OK")
}

func writeResponse(w http.ResponseWriter, content string) {
	if _, err := io.WriteString(w, content); err != nil {
		log.Printf("write response: %v", err)
	}
}
