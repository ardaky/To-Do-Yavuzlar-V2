package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func register(w http.ResponseWriter, r *http.Request) {
	corsEkle(w, "POST, OPTIONS", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(200)
		return
	}

	if r.Method != "POST" {
		w.WriteHeader(405)
		w.Write([]byte("Desteklenmeyen metod"))
		return
	}

	var u User
	err := json.NewDecoder(r.Body).Decode(&u)
	if err != nil {
		w.WriteHeader(400)
		w.Write([]byte("Gecersiz istek gövdesi"))
		return
	}

	if len(u.Password) < 6 {
		w.WriteHeader(400)
		w.Write([]byte("Sifre en az 6 karakter olmalidir"))
		return
	}

	sifreHash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Sifreleme hatasi", 500)
		return
	}

	u.ID = uuid.New()
	u.Password = string(sifreHash)

	err = db.Create(&u).Error
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{"error": "Bu kullanici adi sistemde mevcut"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{"durum": "kayit basarili"})
}

func login(w http.ResponseWriter, r *http.Request) {
	corsEkle(w, "POST, OPTIONS", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(200)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Metoda  izin verilmedi", 405)
		return
	}

	var veri User
	err := json.NewDecoder(r.Body).Decode(&veri)
	if err != nil {
		http.Error(w, "Gecersiz json", 400)
		return
	}

	var dbKullanici User
	err = db.First(&dbKullanici, "username = ?", veri.Username).Error
	if err != nil {
		w.WriteHeader(401)
		w.Write([]byte("Kimlik dogrulama basarisiz"))
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbKullanici.Password), []byte(veri.Password))
	if err != nil {
		w.WriteHeader(401)
		w.Write([]byte("Kimlik dogrulama basarisiz"))
		return
	}

	claims := jwt.MapClaims{
		"username": dbKullanici.Username,
		"exp":      time.Now().Add(2 * time.Hour).Unix(),
	}

	tokenYapisi := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenMetni, err := tokenYapisi.SignedString(gizliKey)
	if err != nil {
		http.Error(w, "Token hatasi", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": tokenMetni})
}

func TodoServis(w http.ResponseWriter, r *http.Request) {
	corsEkle(w, "GET, POST, PUT, DELETE, OPTIONS", "Content-Type, Authorization")

	if r.Method == "OPTIONS" {
		w.WriteHeader(200)
		return
	}

	aktifKullanici := kontrol(r)
	if aktifKullanici == "" {
		w.WriteHeader(401)
		w.Write([]byte("Gecersiz veya eksik token"))
		return
	}

	if r.Method == "GET" {
		var listele []Todo
		err := db.Where("username = ?", aktifKullanici).Find(&listele).Error
		if err != nil {
			http.Error(w, "Veritabanı hatası", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(listele)
		return
	}

	if r.Method == "POST" {
		var veri Todo
		err := json.NewDecoder(r.Body).Decode(&veri)
		if err != nil {
			w.WriteHeader(400)
			w.Write([]byte("Bad request Veri okunuyor hatasi"))
			return
		}

		temizBaslik := strings.TrimSpace(veri.Title)
		if temizBaslik == "" || len(temizBaslik) < 3 {
			w.WriteHeader(400)
			w.Write([]byte("Gorev basligi bos veya 3 karakterden az olamaz !"))
			return
		}

		veri.ID = uuid.New()
		veri.Username = aktifKullanici
		veri.Title = temizBaslik
		veri.CreatedAt = time.Now().Unix()

		err = db.Create(&veri).Error
		if err != nil {
			http.Error(w, "Kayit sirasinda bir hata olustu", 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(veri)
		return
	}

	idParametresi := strings.TrimPrefix(r.URL.Path, "/api/v1/todos/")

	if r.Method == "PUT" {
		var mevcutTodo Todo
		err := db.First(&mevcutTodo, "id = ? AND username = ?", idParametresi, aktifKullanici).Error
		if err != nil {
			w.WriteHeader(404)
			w.Write([]byte("Ilgili gorev bulunamadi"))
			return
		}

		var gelenVeri Todo
		err = json.NewDecoder(r.Body).Decode(&gelenVeri)
		if err != nil {
			w.WriteHeader(400)
			w.Write([]byte("Gecersiz guncelleme verisi"))
			return
		}

		mevcutTodo.Title = gelenVeri.Title
		mevcutTodo.Completed = gelenVeri.Completed

		err = db.Save(&mevcutTodo).Error
		if err != nil {
			http.Error(w, "Veritabanina yazma hatasi", 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(mevcutTodo)
		return
	}

	if r.Method == "DELETE" {
		islem := db.Delete(&Todo{}, "id = ? AND username = ?", idParametresi, aktifKullanici)
		if islem.Error != nil {
			w.WriteHeader(500)
			w.Write([]byte("Silme islemi maalesef basarisiz oldu"))
			return
		}

		if islem.RowsAffected == 0 {
			w.WriteHeader(404)
			w.Write([]byte("Silinmek istenen kayit zaten yok veya yetkiniz yok"))
			return
		}

		w.WriteHeader(200)
		w.Write([]byte("Silindi"))
		return
	}

	w.WriteHeader(405)
}
