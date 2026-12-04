package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"filippo.io/age"
	"github.com/jackc/pgx/v5"
	"github.com/maxxpixels/go-monolith/internal/backup"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
)

func main() {
	base, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(base, 2*time.Hour)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "db-backup:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	const usage = "usage: db-backup create | keygen DIRECTORY | fetch FILENAME | verify ARCHIVE | restore ARCHIVE | rotate ARCHIVE | field-keygen FILE NEW_KEY_ID | field-prepare | field-rekey | field-verify"
	if len(args) > 0 && args[0] == "field-keygen" {
		if len(args) != 3 {
			return errors.New(usage)
		}
		return fieldcrypto.WriteRotatedKeyring(args[1], args[2], os.Getenv("DB_FIELD_KEYRING_FILE"))
	}
	if len(args) == 1 {
		switch args[0] {
		case "field-prepare", "field-rekey", "field-verify":
			return runFieldOperation(ctx, args[0])
		}
	}
	if len(args) == 0 || len(args) > 2 {
		return errors.New(usage)
	}
	if args[0] == "create" && len(args) == 1 {
		bunny, err := backup.BunnyFromEnvironment(os.Getenv("BUNNY_STORAGE_ZONE_NAME"))
		if err != nil {
			return err
		}
		a, err := backup.CreateFromEnvironment(ctx)
		if err != nil {
			return err
		}
		if err := json.NewEncoder(os.Stdout).Encode(a); err != nil {
			return err
		}
		if bunny != nil {
			if err := bunny.Upload(ctx, a); err != nil {
				return fmt.Errorf("encrypted local backup retained; Bunny upload failed: %w", err)
			}
		}
		return nil
	}
	if len(args) != 2 {
		return errors.New(usage)
	}
	if args[0] == "keygen" {
		return keygen(args[1])
	}
	keys, err := backup.ReadVerificationKeys(os.Getenv("DB_BACKUP_VERIFY_KEYS_FILE"))
	if err != nil {
		return err
	}
	if args[0] == "fetch" {
		bunny, err := backup.BunnyFromEnvironment(os.Getenv("BUNNY_STORAGE_ZONE_NAME"))
		if err != nil {
			return err
		}
		if bunny == nil {
			return errors.New("private Bunny Storage is not configured")
		}
		a, err := bunny.Fetch(ctx, backup.Directory(), args[1], keys)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(a)
	}
	identities, err := backup.ReadIdentities(os.Getenv("DB_BACKUP_IDENTITIES_FILE"))
	if err != nil {
		return err
	}
	var out any
	switch args[0] {
	case "restore":
		out, err = backup.Restore(ctx, args[1], os.Getenv("DB_RESTORE_DATABASE_URL"), keys, identities)
	case "verify":
		out, err = backup.Verify(args[1], keys, identities)
	case "rotate":
		var recipients []age.Recipient
		recipients, err = backup.ReadRecipients(os.Getenv("DB_BACKUP_RECIPIENTS_FILE"))
		if err != nil {
			return err
		}
		signer, readErr := backup.ReadSigningKey(os.Getenv("DB_BACKUP_SIGNING_KEY_FILE"))
		if readErr != nil {
			return readErr
		}
		defer clear(signer)
		out, err = backup.Rotate(args[1], backup.Directory(), keys, identities, recipients, signer)
	default:
		return errors.New(usage)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(out)
}

func keygen(dir string) error {
	if err := os.Mkdir(dir, 0700); err != nil {
		return fmt.Errorf("key directory must be new: %w", err)
	}
	i, err := age.GenerateHybridIdentity()
	if err != nil {
		return err
	}
	pub, signing, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	defer clear(signing)
	for _, file := range []struct{ name, contents string }{
		{"restore.identity", i.String()},
		{"backup.recipient", i.Recipient().String()},
		{"backup.signing", base64.StdEncoding.EncodeToString(signing.Seed())},
		{"backup.verify", base64.StdEncoding.EncodeToString(pub)},
	} {
		if err := os.WriteFile(filepath.Join(dir, file.name), []byte(file.contents+"\n"), 0600); err != nil {
			return err
		}
	}
	return nil
}

func runFieldOperation(ctx context.Context, action string) error {
	dsn := os.Getenv("DB_FIELD_MIGRATION_DATABASE_URL")
	if dsn == "" {
		return errors.New("set an explicit DB_FIELD_MIGRATION_DATABASE_URL")
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return errors.New("cannot connect to field migration database")
	}
	defer conn.Close(context.Background())
	if action == "field-prepare" {
		return fieldcrypto.Prepare(ctx, conn)
	}
	ring, err := fieldcrypto.Load(os.Getenv("DB_FIELD_KEYRING_FILE"))
	if err != nil {
		return err
	}
	var result any
	if action == "field-rekey" {
		result, err = ring.Rekey(ctx, conn)
	} else {
		result, err = ring.VerifyColumns(ctx, conn)
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
