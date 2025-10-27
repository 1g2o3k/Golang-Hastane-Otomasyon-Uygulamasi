package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"

	_ "github.com/lib/pq"
)

var db *sql.DB
var tmpl *template.Template

func main() {
	var err error

	// PostgreSQL bağlantısı
	connStr := "host=localhost port=5432 user=<postgre_kullanici_adin> password=<postgre_sifre> dbname=<veri_tabani_adi> sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal("Veritabanına bağlanılamadı:", err)
	}
	defer db.Close()

	// HTML şablonlarını yükle
	tmpl = template.Must(template.ParseGlob("templates/*.html"))

	// Statik dosyaları (CSS/JS) servis et
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Rotalar
	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/hastalar", HastalarHandler)
	http.HandleFunc("/hasta-ekle", HastaEkleHandler)
	
	log.Println("Sunucu çalışıyor: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl.ExecuteTemplate(w, "index.html", nil)
}

type Hasta struct {
	ID       int
	AdSoyad  string
	Yas      int
	Cinsiyet string
}

func HastalarHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, adsoyad, yas, cinsiyet FROM hastalar ORDER BY id")
	if err != nil {
		http.Error(w, "Veritabanı hatası", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var hastalar []Hasta
	for rows.Next() {
		var h Hasta
		err := rows.Scan(&h.ID, &h.AdSoyad, &h.Yas, &h.Cinsiyet)
		if err != nil {
			log.Printf("Veri okuma hatası: %v", err)
			continue
		}
		hastalar = append(hastalar, h)
	}

	tmpl.ExecuteTemplate(w, "hastalar.html", hastalar)
}

func HastaEkleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl.ExecuteTemplate(w, "hasta-ekle.html", nil)
		return
	}

	if r.Method == "POST" {
		adSoyad := r.FormValue("adsoyad")
		yasStr := r.FormValue("yas")
		cinsiyet := r.FormValue("cinsiyet")

		yas, err := strconv.Atoi(yasStr)
		if err != nil {
			http.Error(w, "Geçersiz yaş değeri", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("INSERT INTO hastalar (adsoyad, yas, cinsiyet) VALUES ($1, $2, $3)",
			adSoyad, yas, cinsiyet)
		if err != nil {
			http.Error(w, "Veritabanına kayıt eklenemedi", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/hastalar", http.StatusSeeOther)
	}
}

func HastaSilHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		idStr := r.FormValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Geçersiz ID", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("DELETE FROM hastalar WHERE id = $1", id)
		if err != nil {
			http.Error(w, "Silme işlemi başarısız", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/hastalar", http.StatusSeeOther)
	}
}

func HastaDuzenleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Geçersiz ID", http.StatusBadRequest)
			return
		}

		var h Hasta
		err = db.QueryRow("SELECT id, adsoyad, yas, cinsiyet FROM hastalar WHERE id = $1", id).
			Scan(&h.ID, &h.AdSoyad, &h.Yas, &h.Cinsiyet)
		if err != nil {
			http.Error(w, "Hasta bulunamadı", http.StatusNotFound)
			return
		}

		tmpl.ExecuteTemplate(w, "hasta-duzenle.html", h)
		return
	}

	if r.Method == "POST" {
		idStr := r.FormValue("id")
		adSoyad := r.FormValue("adsoyad")
		yasStr := r.FormValue("yas")
		cinsiyet := r.FormValue("cinsiyet")

		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Geçersiz ID", http.StatusBadRequest)
			return
		}

		yas, err := strconv.Atoi(yasStr)
		if err != nil {
			http.Error(w, "Geçersiz yaş değeri", http.StatusBadRequest)
			return
		}

		_, err = db.Exec("UPDATE hastalar SET adsoyad = $1, yas = $2, cinsiyet = $3 WHERE id = $4",
			adSoyad, yas, cinsiyet, id)
		if err != nil {
			http.Error(w, "Güncelleme başarısız", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/hastalar", http.StatusSeeOther)
	}
}
