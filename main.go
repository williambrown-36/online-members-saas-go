package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type Account struct{ Tenant, ID, Name, State string }
type Workspace struct {
	accounts map[string]Account
	client   *PresenceClient
}

func (w *Workspace) online(tenant string) ([]map[string]any, error) {
	return w.client.Presence("workspace-" + tenant)
}

func main() {
	w := &Workspace{accounts: map[string]Account{}, client: NewPresenceClient()}
	http.HandleFunc("/online", func(rw http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			http.Error(rw, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		tenant := strings.TrimSpace(req.URL.Query().Get("tenant"))
		if tenant == "" {
			http.Error(rw, "tenant is required", http.StatusBadRequest)
			return
		}
		members, err := w.online(tenant)
		if err != nil {
			http.Error(rw, err.Error(), http.StatusBadGateway)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(map[string]any{"tenant": tenant, "online": members})
	})
	log.Println("presence service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
