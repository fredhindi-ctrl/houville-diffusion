package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
)

// Diagnostic : se connecte avec la session en base et affiche tous les événements reçus pendant
// 20 s (raison d'un refus de connexion comprise). N'envoie rien.
// Usage : go run ./cmd/connect-diag   (SUPABASE_URL, SUPABASE_DB_PASSWORD)
func main() {
	ctx := context.Background()
	ref, _, _ := strings.Cut(strings.TrimPrefix(os.Getenv("SUPABASE_URL"), "https://"), ".supabase.co")
	dsn := fmt.Sprintf("postgres://postgres:%s@db.%s.supabase.co:5432/postgres?sslmode=require", os.Getenv("SUPABASE_DB_PASSWORD"), ref)
	container, err := sqlstore.New(ctx, "postgres", dsn, waLog.Noop)
	if err != nil {
		fmt.Println("Connexion store :", err)
		os.Exit(1)
	}
	device, err := container.GetFirstDevice(ctx)
	if err != nil || device.ID == nil {
		fmt.Println("Aucun appareil appairé :", err)
		os.Exit(1)
	}
	fmt.Println("Appareil en base :", device.ID)
	client := whatsmeow.NewClient(device, waLog.Stdout("Client", "WARN", false))
	client.EnableAutoReconnect = false
	client.AddEventHandler(func(evt any) { fmt.Printf("ÉVÉNEMENT %T : %+v\n", evt, evt) })
	if err := client.Connect(); err != nil {
		fmt.Println("Connect() :", err)
		os.Exit(1)
	}
	time.Sleep(20 * time.Second)
	fmt.Println("Connecté à la fin :", client.IsConnected(), "/ authentifié :", client.IsLoggedIn())
	client.Disconnect()
}
