package main

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func corsEkle(w http.ResponseWriter, metotlar string, basliklar string) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", metotlar)
	w.Header().Set("Access-Control-Allow-Headers", basliklar)
}

func kontrol(r *http.Request) string {
	headerVerisi := r.Header.Get("Authorization")
	if headerVerisi == "" {
		return ""
	}

	dilimler := strings.Split(headerVerisi, " ")
	if len(dilimler) != 2 || dilimler[0] != "Bearer" {
		return ""
	}

	token, err := jwt.Parse(dilimler[1], func(t *jwt.Token) (interface{}, error) {
		if t.Method.Alg() != "HS256" {
			return nil, fmt.Errorf("gecersiz algoritma")
		}
		return gizliKey, nil
	})

	if err != nil {
		return ""
	}

	if !token.Valid {
		return ""
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return ""
	}

	kullaniciVerisi := claims["username"]
	kullanici, ok := kullaniciVerisi.(string)
	if !ok {
		return ""
	}

	return kullanici
}
