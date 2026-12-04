package backup

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"

	"filippo.io/age"
	"github.com/jackc/pgx/v5"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
)

// Restore writes only to an empty destination and lets PostgreSQL roll back the entire restore on error.
func Restore(ctx context.Context, path, targetDSN string, keys []ed25519.PublicKey, identities []age.Identity) (Manifest, error) {
	return RestoreWithOptions(ctx, path, targetDSN, keys, identities, portableOptionsFromEnvironment())
}

func RestoreWithOptions(ctx context.Context, path, targetDSN string, keys []ed25519.PublicKey, identities []age.Identity, opts PortableOptions) (Manifest, error) {
	if targetDSN == "" {
		return Manifest{}, errors.New("an explicit restore database is required")
	}
	conn, err := pgx.Connect(ctx, targetDSN)
	if err != nil {
		return Manifest{}, errors.New("cannot connect to restore database")
	}
	defer conn.Close(context.Background())
	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock(805419202122893)").Scan(&locked); err != nil || !locked {
		return Manifest{}, errors.New("could not lock restore destination")
	}
	var nonempty bool
	err = conn.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM pg_namespace
			WHERE nspname NOT LIKE 'pg_%' AND nspname NOT IN ('public', 'information_schema'))
		OR EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public')
		OR EXISTS (SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='public')
		OR EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid=t.typnamespace WHERE n.nspname='public')
		OR EXISTS (SELECT 1 FROM pg_extension WHERE extname <> 'plpgsql')`).Scan(&nonempty)
	if err != nil {
		return Manifest{}, errors.New("could not verify restore destination is empty")
	}
	if nonempty {
		return Manifest{}, errors.New("restore destination must be a new, empty PostgreSQL database")
	}

	ciphertext, manifest, err := verifiedCiphertext(path, keys)
	if err != nil {
		return Manifest{}, err
	}
	defer ciphertext.Close()
	plaintext, err := age.Decrypt(ciphertext, identities...)
	if err != nil {
		return Manifest{}, err
	}
	// Authenticate to EOF, then stream the archive without a plaintext temp file.
	if _, err := io.Copy(io.Discard, plaintext); err != nil {
		return Manifest{}, fmt.Errorf("decrypt archive: %w", err)
	}
	if _, err := ciphertext.Seek(0, io.SeekStart); err != nil {
		return Manifest{}, err
	}
	plaintext, err = age.Decrypt(ciphertext, identities...)
	if err != nil {
		return Manifest{}, err
	}
	if manifest.Portable == nil {
		return manifest, restoreStream(ctx, targetDSN, plaintext)
	}
	var fields *fieldcrypto.Ring
	if opts.FieldKeysFile != "" {
		fields, err = fieldcrypto.Load(opts.FieldKeysFile)
		if err != nil {
			return Manifest{}, err
		}
	} else if manifest.Portable.KYC {
		return Manifest{}, errors.New("set DB_FIELD_KEYRING_FILE to the destination keyring to restore this portable archive")
	}
	if manifest.Portable.Authenticators {
		if _, err := fieldcrypto.PortalCipher(opts.PortalKey); err != nil {
			return Manifest{}, err
		}
	}
	info, err := inspectCluster(ctx, conn)
	if err != nil {
		return Manifest{}, err
	}
	err = onDisposableStage(ctx, opts.StageURL, info, func(stage string, stagedDB *pgx.Conn) error {
		if err := restoreStream(ctx, stage, plaintext); err != nil {
			return err
		}
		if fields != nil {
			if err := fieldcrypto.Prepare(ctx, stagedDB); err != nil {
				return err
			}
			if _, err := fields.Rekey(ctx, stagedDB); err != nil {
				return err
			}
		}
		if manifest.Portable.Authenticators {
			if _, err := transformAuthenticators(ctx, stagedDB, opts.PortalKey, true); err != nil {
				return err
			}
		}
		return copyDatabase(ctx, stage, targetDSN)
	})
	return manifest, err
}

func restoreStream(ctx context.Context, targetDSN string, archive io.Reader) error {
	cmd, err := databaseCommand(ctx, targetDSN, "pg_restore", "--no-password", "--single-transaction", "--exit-on-error", "--no-owner", "--no-privileges")
	if err != nil {
		return err
	}
	cmd.Stdin = archive
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pg_restore failed and the restore transaction was rolled back: %w", err)
	}
	return nil
}
