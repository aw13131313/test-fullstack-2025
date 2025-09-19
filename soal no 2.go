package main

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// User adalah struct untuk data pengguna
type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginPayload adalah struct untuk menerima input dari body request
type LoginPayload struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var (
	rdb *redis.Client
	ctx = context.Background()
)

// initRedisClient menginisialisasi koneksi ke Redis
func initRedisClient() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Ganti dengan alamat Redis Anda
		Password: "",               // Tanpa kata sandi
		DB:       0,                // Gunakan DB default
	})

	// PING untuk menguji koneksi ke Redis
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Gagal terhubung ke Redis: %v", err)
	}
	log.Println("Berhasil terhubung ke Redis!")
}

// seedDataRedis mengisi data dummy ke Redis
func seedDataRedis() {
	user := User{
		Realname: "Aberto Doni Sianturi",
		Email:    "adss@gmail.com",
		Password: hashSHA1("password123"), // Ganti dengan kata sandi yang di-hash
	}

	userData, err := json.Marshal(user)
	if err != nil {
		log.Fatalf("Gagal marshal data pengguna: %v", err)
	}

	// Format key: login_<username>
	key := "login_aberto"
	err = rdb.Set(ctx, key, userData, 0).Err()
	if err != nil {
		log.Fatalf("Gagal menyimpan data ke Redis: %v", err)
	}
	log.Println("Data pengguna dummy berhasil disimpan ke Redis dengan key:", key)
}

// hashSHA1 mengenkripsi string menggunakan algoritma SHA1
func hashSHA1(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// loginHandler menangani permintaan login
func loginHandler(c *fiber.Ctx) error {
	var payload LoginPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Permintaan tidak valid"})
	}

	// Dapatkan data pengguna dari Redis menggunakan key yang sesuai
	key := "login_" + payload.Username
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Pengguna tidak ditemukan"})
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mengambil data dari Redis"})
	}

	var user User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mengurai data pengguna"})
	}

	// Hash kata sandi yang diterima dari request dan bandingkan dengan yang ada di Redis
	hashedPassword := hashSHA1(payload.Password)
	if hashedPassword != user.Password {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Kata sandi salah"})
	}

	// Login berhasil
	return c.JSON(fiber.Map{"message": "Login berhasil!", "user": user})
}

func main() {
	// Inisialisasi koneksi Redis
	initRedisClient()
	// Isi data dummy ke Redis (hanya sekali)
	seedDataRedis()

	// Buat aplikasi Fiber baru
	app := fiber.New()

	// Definisikan route untuk login
	app.Post("/login", loginHandler)

	// Mulai server
	log.Fatal(app.Listen(":3000"))
}