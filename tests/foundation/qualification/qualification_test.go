// Candidate qualification only; these packages are not linked to Netrix yet.
package qualification

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	radius "github.com/sergle/radius/v2"
	_ "modernc.org/sqlite"
)

func TestDriverCandidates(t *testing.T) {
	for _, name := range []string{"pgx", "mysql", "sqlite"} {
		if !slices.Contains(sql.Drivers(), name) {
			t.Fatalf("driver %s not registered", name)
		}
	}
	// SQLite exercises real persistent storage, not a mock. PostgreSQL,
	// MySQL and MariaDB live engine qualification is a P03 gate.
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "candidate.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, "CREATE TABLE ledger (id INTEGER PRIMARY KEY, units INTEGER NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO ledger VALUES (1, 150)"); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	tx, err = db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO ledger VALUES (2, 300)"); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	var sum int
	if err := db.QueryRowContext(ctx, "SELECT SUM(units) FROM ledger").Scan(&sum); err != nil || sum != 150 {
		t.Fatalf("transaction mismatch: %d %v", sum, err)
	}
}

func TestRadiusCodec(t *testing.T) {
	const secret = "synthetic-shared-secret"
	p := radius.Request(radius.AccessRequest, secret)
	p.AddAVP(radius.AVP{Type: radius.AttrUserName, Value: []byte("fixture")})
	if err := p.AddPassword("fixture-password"); err != nil {
		t.Fatal(err)
	}
	wire, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if len(wire) < 38 || wire[20] != byte(radius.AttrMessageAuthenticator) {
		t.Fatal("Message-Authenticator must be first")
	}
	opts := &radius.DecodeOptions{RequireMessageAuthenticator: true, ValidateAttributes: true}
	decoded, err := radius.DecodeRequestWithOptions(secret, wire, opts)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.GetUsername() != "fixture" || decoded.GetPassword() != "fixture-password" {
		t.Fatal("PAP codec mismatch")
	}
	bad := append([]byte(nil), wire...)
	bad[len(bad)-1] ^= 1
	if _, err := radius.DecodeRequestWithOptions(secret, bad, opts); err == nil {
		t.Fatal("tampered packet accepted")
	}
	if _, err := radius.DecodeRequestWithOptions(secret, wire[:19], opts); err == nil {
		t.Fatal("truncated packet accepted")
	}
	if _, err := radius.DecodeRequestWithOptions("wrong-secret", wire, opts); err == nil {
		t.Fatal("wrong secret accepted")
	}
	response, err := decoded.ReplyAccept().Encode()
	if err != nil {
		t.Fatal(err)
	}
	reply, err := radius.DecodeReplyWithOptions(secret, response, wire[4:20], opts)
	if err != nil || reply.Code != radius.AccessAccept {
		t.Fatalf("reply mismatch: %v", err)
	}
}

func TestRadiusUDP(t *testing.T) {
	const secret = "synthetic-shared-secret"
	srv := radius.NewServer("127.0.0.1:0", secret, radius.HandlerFunc(func(_ context.Context, req *radius.Packet) *radius.Packet {
		if req.GetUsername() == "fixture" && req.GetPassword() == "fixture-password" {
			return req.ReplyAccept()
		}
		return req.ReplyReject()
	}))
	srv.SetRequireMessageAuthenticator(true)
	if err := srv.SetMaxConcurrent(4); err != nil {
		t.Fatal(err)
	}
	if err := srv.Listen(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve() }()
	defer func() {
		srv.Stop()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("candidate server did not stop")
		}
	}()
	client := radius.NewRadClient(srv.Addr().String(), secret)
	client.SetRequireMessageAuthenticator(true)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, tc := range []struct {
		password string
		want     radius.PacketCode
	}{
		{"fixture-password", radius.AccessAccept},
		{"wrong-password", radius.AccessReject},
	} {
		req := client.NewAccessRequest()
		req.AddAVP(radius.AVP{Type: radius.AttrUserName, Value: []byte("fixture")})
		if err := req.AddPassword(tc.password); err != nil {
			t.Fatal(err)
		}
		reply, err := client.SendContext(ctx, req)
		if err != nil || reply.Code != tc.want {
			t.Fatalf("UDP decision mismatch: %v", err)
		}
	}
}
