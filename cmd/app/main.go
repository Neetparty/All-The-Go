package main

import (
	"flag"
	"log"

	"github.com/Neetparty/All-The-Go/internal/config"
	"github.com/Neetparty/All-The-Go/internal/server"
)

// main เริ่ม API และรายงาน error หลัง run ทำงานครบแล้ว
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run อ่าน configuration ส่วนการประกอบ Gin และ lifecycle อยู่ใน internal/server
func run() error {
	addr := flag.String("addr", "127.0.0.1:8080", "ที่อยู่ HTTP ของ API")
	flag.Parse()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return server.Run(*addr, cfg.Database)
}
