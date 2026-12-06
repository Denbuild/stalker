package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "адрес HTTP")
	dir := flag.String("data", "./data", "каталог сохранений (один сервер)")
	unit := flag.Duration("unit", 15*time.Second, "длительность короткого похода")
	flag.Parse()
	if *unit <= 0 || *unit > 24*time.Hour {
		log.Fatal("unit должен быть положительным и не больше 24h")
	}
	if err := os.MkdirAll(*dir, 0700); err != nil {
		log.Fatal(err)
	}
	ln, e := net.Listen("tcp", *addr)
	if e != nil {
		log.Fatal(e)
	}
	fmt.Println(ln.Addr())
	srv := http.Server{Handler: &Server{dir: *dir, now: time.Now, unit: *unit}, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	log.Fatal(srv.Serve(ln))
}
