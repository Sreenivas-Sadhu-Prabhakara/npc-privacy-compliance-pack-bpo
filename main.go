// Command npc-privacy-compliance-pack-bpo keeps the records a small Philippine
// BPO needs under the Data Privacy Act of 2012 in one place: the records of
// processing activities, the registration triage, the Data Protection Officer
// pack, and an append-only personal data breach register with the 72-hour
// clock running on it.
//
// It is a record-keeping and preparation aid. It is not legal advice. It does
// not make anyone compliant, certified or registered, it files nothing with the
// National Privacy Commission, and it is connected to no government system.
//
// It is one binary with no dependencies outside the Go standard library. It
// serves a small web interface on the loopback address and stores everything in
// a plain JSON file on the same machine. It makes no outbound network
// connection of any kind: no telemetry, no update check, and no link to any
// government portal.
package main

import (
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed web
var webFiles embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on; loopback only unless you deliberately change it")
	data := flag.String("data", "./npc-privacy-compliance-pack-bpo-data.json", "path to the local data file")
	flag.Parse()

	if err := run(*addr, *data); err != nil {
		log.Fatalf("npc-privacy-compliance-pack-bpo: %v", err)
	}
}

func run(addr, data string) error {
	store, err := OpenStore(data)
	if err != nil {
		return err
	}

	ui, err := fs.Sub(webFiles, "web")
	if err != nil {
		return fmt.Errorf("could not open the embedded interface: %w", err)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("could not listen on %s: %w", addr, err)
	}

	server := &http.Server{
		Handler:           NewServer(store, ui),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	out := log.New(os.Stdout, "", 0)
	out.Printf("NPC Privacy Compliance Pack for BPO")
	out.Printf("  open      http://%s", listener.Addr().String())
	out.Printf("  data file %s", store.Path())
	out.Printf("  private   owner-only permissions; anyone who can read that path can read the pack")
	out.Printf("  offline   nothing is sent anywhere; stop with Ctrl-C")
	out.Printf("  not legal advice — a record-keeping and preparation aid")

	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
