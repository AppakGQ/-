// jwtgen — вспомогательная утилита для демонстрации: выпускает JWT с заданным сроком.
// Пример (просроченный токен для сценария 9):
//
//	go run ./cmd/jwtgen -uid 1 -role ADMIN -ttl -1m
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/AppakGQ/library-management-api/internal/config"
	"github.com/AppakGQ/library-management-api/internal/services"
)

func main() {
	uid := flag.Int("uid", 1, "ID пользователя")
	role := flag.String("role", "USER", "роль: USER или ADMIN")
	ttl := flag.Duration("ttl", -1, "срок действия (отрицательный — уже просрочен), например -1m или 30m")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	token, exp, err := services.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL).GenerateWithTTL(*uid, *role, *ttl)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("expiresAt: %s", exp.Format("2006-01-02 15:04:05"))
	fmt.Println(token)
}
