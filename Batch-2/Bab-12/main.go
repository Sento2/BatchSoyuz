package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/golang-jwt/jwt/v5"
)

// Kunci rahasia untuk menandatangani token.
// PENTING: Di production, simpan ini di Environment Variable, jangan hardcode!
var jwtKey = "rahasia_super_negara"

// Struct untuk menampung data login dari user
type Credentials struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

// Struct untuk payload JWT (Claims)
type Claims struct {
    Username string `json:"username"`
    jwt.RegisteredClaims
}
func Login(w http.ResponseWriter, r *http.Request) {
     var creds Credentials
     err := json.NewDecoder(r.Body).Decode(&creds)
     if err != nil {
          w.WriteHeader(http.StatusBadRequest)
          return
     }

     // Validasi kredensial (contoh sederhana)
     if creds.Username != "user" || creds.Password != "password" {
          w.WriteHeader(http.StatusUnauthorized)
          w.Write([]byte("Username atau password salah"))
          return
     }

     // Membuat token JWT
     expirationTime := time.Now().Add(5 * time.Minute)
     claims := &Claims{
          Username: creds.Username,
          RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(expirationTime),
          },
     }

     token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
     tokenString, err := token.SignedString([]byte(jwtKey))
     if err != nil {
          w.WriteHeader(http.StatusInternalServerError)
          return
     }

     // Mengirim token ke klien
     w.WriteHeader(http.StatusOK)
     w.Write([]byte(tokenString))
}
func AuthMiddleware(next http.Handler) http.Handler {
     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
         authHeader := r.Header.Get("Authorization")
         if authHeader == "" {
              w.WriteHeader(http.StatusUnauthorized)
              w.Write([]byte("Token tidak ditemukan"))
              return
         }

         tokenString := strings.TrimPrefix(authHeader, "Bearer ")
         if tokenString == authHeader { // Jika tidak ada prefix Bearer
             w.WriteHeader(http.StatusUnauthorized)
             w.Write([]byte("Format token salah"))
             return
         }

         claims := &Claims{}
         token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
              return []byte(jwtKey), nil
         })
         if err != nil || !token.Valid {
              w.WriteHeader(http.StatusUnauthorized)
              w.Write([]byte("Token tidak valid"))
              return
         }
          // Lanjut ke handler berikutnya
         next.ServeHTTP(w, r)
     })
}
func main() {
     r := chi.NewRouter()
     r.Use(middleware.Logger)

     r.Post("/login", Login)

     r.Group(func(r chi.Router) {
          r.Use(AuthMiddleware)
          r.Get("/protected", func(w http.ResponseWriter, r *http.Request) {
               w.Write([]byte("Ini adalah endpoint yang dilindungi"))
          })
     })

     http.ListenAndServe(":3000", r)
}