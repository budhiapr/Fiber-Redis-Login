package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

var (
	redisClient *redis.Client
	ctx         = context.Background()
)

// Struktur data pengguna yang di simpan di Redis
type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Hash SHA1 dari string.
func hashSHA1(s string) string {
	hasher := sha1.New()
	hasher.Write([]byte(s))
	return hex.EncodeToString(hasher.Sum(nil))
}

func init() {
	// Koneksi ke Redis saat aplikasi dimulai (Saya menggunakan Redis lokal tanpa password dan menggunakan Docker).
	redisClient = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Test Koneksi ke Redis.
	if _, err := redisClient.Ping(ctx).Result(); err != nil {
		log.Fatalf("Gagal terhubung ke Redis: %v", err)
	}

	fmt.Println("Berhasil terhubung ke Redis!")

	// Isi data pengguna dummy ke Redis untuk uji coba.
	passwordHash := hashSHA1("Rahasia123")
	dummyUser := User{
		Realname: "Budhi Apriyanto",
		Email:    "budhiapriyanto@swi.my.id",
		Password: passwordHash,
	}
	userJSON, _ := json.Marshal(dummyUser)
	redisClient.Set(ctx, "budhiapriyanto@swi.my.id", userJSON, 0)
}

func main() {
	app := fiber.New()

	// POST /login untuk autentikasi usr
	app.Post("/login", func(c *fiber.Ctx) error {
		var loginCreds struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&loginCreds); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format permintaan tidak valid"})
		}

		// Ambil data pengguna dari Redis.
		key := loginCreds.Email
		userJSON, err := redisClient.Get(ctx, key).Result()

		if err == redis.Nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Pengguna tidak ditemukan"})
		} else if err != nil {
			log.Printf("Gagal mengambil data dari Redis: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Terjadi kesalahan server"})
		}

		var user User
		if err := json.Unmarshal([]byte(userJSON), &user); err != nil {
			log.Printf("Gagal mengurai data pengguna: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Terjadi kesalahan server"})
		}

		// Verifikasi kata sandi.
		if hashSHA1(loginCreds.Password) != user.Password {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Kata sandi salah"})
		}

		// Jika verifikasi berhasil, kirim respons bahawa login berhasil
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Login berhasil",
			"user": fiber.Map{
				"realname": user.Realname,
				"email":    user.Email,
			},
		})
	})

	log.Fatal(app.Listen(":3000"))
}
