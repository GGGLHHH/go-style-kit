// Billingd 是发票服务。
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"example.com/clean/billing"
)

var addr = flag.String("addr", "localhost:8080", "监听的地址")

func main() {
	flag.Parse()
	s := billing.NewService(&billing.MemoryRepository{})
	mux := http.NewServeMux()
	mux.HandleFunc("POST /invoices/{id}/pay", func(w http.ResponseWriter, r *http.Request) {
		err := s.Pay(r.Context(), r.PathValue("id"))
		switch {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, billing.ErrNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, billing.ErrNotOpen):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			log.Printf("pay: %v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	})
	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	fmt.Fprintln(os.Stderr, "listening on", *addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
