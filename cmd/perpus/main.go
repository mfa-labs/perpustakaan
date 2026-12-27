// Command perpus runs the library application: it boots the multi-tenant
// control plane, prepares the seed template, and serves the HTTP API and
// frontend with tenants resolved by request host.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"perpus/internal/config"
	"perpus/internal/database"
	"perpus/internal/domain"
	"perpus/internal/router"
	"perpus/internal/tenant"
)

func main() {
	cfg := config.Load()

	if len(os.Args) > 1 {
		runCommand(cfg, os.Args[1:])
		return
	}

	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		log.Fatalf("init tenant manager: %v", err)
	}
	defer func() {
		if err := mgr.Close(); err != nil {
			log.Printf("close tenant manager: %v", err)
		}
	}()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(cfg, mgr),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("perpus listening on http://localhost:%s", cfg.Port)
		if len(cfg.PlatformDomains) > 0 {
			log.Printf("platform admin: http://%s:%s/login", cfg.PlatformDomains[0], cfg.Port)
		}
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Println("perpus stopped")
}

func runCommand(cfg config.Config, args []string) {
	svc := domain.New(cfg, nil)
	switch args[0] {
	case "setup-domain":
		status, err := svc.SetupBaseDomain(context.Background())
		if err != nil {
			log.Fatalf("setup-domain: %v", err)
		}
		printDomainStatus(status)
		if !status.Ready {
			log.Printf("domain belum siap (DNS/sertifikat masih diproses); jalankan `perpus domain-status` nanti")
		}
	case "domain-status":
		status, err := svc.BaseDomainStatus(context.Background())
		if err != nil {
			log.Fatalf("domain-status: %v", err)
		}
		printDomainStatus(status)
	case "dev-hosts":
		printDevHosts(cfg)
	default:
		log.Fatalf("command tidak dikenal: %s (tersedia: setup-domain, domain-status, dev-hosts)", args[0])
	}
}

func printDomainStatus(status *domain.BaseDomainStatus) {
	raw, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		fmt.Println(status.Error)
		return
	}
	fmt.Println(string(raw))
}

func printDevHosts(cfg config.Config) {
	hosts := map[string]bool{}
	add := func(host string) {
		h := config.NormalizeHost(host)
		if h == "" || h == "localhost" || h == "127.0.0.1" || h == "::1" {
			return
		}
		hosts[h] = true
	}
	for _, d := range cfg.PlatformDomains {
		add(d)
	}
	base := config.NormalizeHost(cfg.TenantBaseDomain)
	add(base)
	for _, d := range cfg.DefaultDomains {
		add(d)
	}
	if base != "" {
		if slug := strings.TrimSpace(cfg.DefaultTenantSlug); slug != "" {
			add(slug + "." + base)
		}
	}
	if _, err := os.Stat(cfg.ControlDBPath); err == nil {
		if db, err := database.OpenReadOnly(cfg.ControlDBPath); err == nil {
			rows, err := db.Query(`SELECT domain FROM tenant_domains ORDER BY domain`)
			if err == nil {
				for rows.Next() {
					var d string
					if rows.Scan(&d) == nil {
						add(d)
					}
				}
				rows.Close()
			}
			_ = db.Close()
		}
	}
	list := make([]string, 0, len(hosts))
	for h := range hosts {
		list = append(list, h)
	}
	sort.Strings(list)
	for _, h := range list {
		fmt.Printf("127.0.0.1 %s\n", h)
	}
}
