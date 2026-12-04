package backup

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"time"

	"filippo.io/age"
	"github.com/jackc/pgx/v5"
	"github.com/maxxpixels/go-monolith/pkg/fieldcrypto"
)

// PortableFields records which column groups must be resealed before restore.
type PortableFields struct {
	KYC            bool `json:"kyc"`
	Authenticators bool `json:"authenticators"`
}

type PortableOptions struct {
	StageURL      string
	FieldKeysFile string
	PortalKey     string
}

func portableOptionsFromEnvironment() PortableOptions {
	return PortableOptions{
		StageURL:      os.Getenv("DB_BACKUP_STAGE_DATABASE_URL"),
		FieldKeysFile: os.Getenv("DB_FIELD_KEYRING_FILE"),
		PortalKey:     os.Getenv("PORTAL_TOTP_ENCRYPTION_KEY"),
	}
}

type clusterInfo struct {
	id    string
	major int
}

func inspectCluster(ctx context.Context, conn *pgx.Conn) (clusterInfo, error) {
	var info clusterInfo
	err := conn.QueryRow(ctx, `SELECT system_identifier::text,
		current_setting('server_version_num')::int / 10000 FROM pg_control_system()`).Scan(&info.id, &info.major)
	if err != nil {
		return clusterInfo{}, errors.New("cannot verify PostgreSQL cluster identity; grant EXECUTE on pg_control_system() to the backup or restore role")
	}
	return info, nil
}

// onDisposableStage creates and removes only a database it owns. Comparing
// PostgreSQL system identifiers also rejects aliases for the source server.
func onDisposableStage(ctx context.Context, stageURL string, reference clusterInfo, run func(string, *pgx.Conn) error) (err error) {
	u, err := url.Parse(stageURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Query().Has("dbname") || u.Query().Has("service") {
		return errors.New("set DB_BACKUP_STAGE_DATABASE_URL to a separate disposable PostgreSQL cluster URL")
	}
	admin, err := pgx.Connect(ctx, stageURL)
	if err != nil {
		return errors.New("cannot connect to the disposable backup cluster")
	}
	defer admin.Close(context.Background())
	info, err := inspectCluster(ctx, admin)
	if err != nil {
		return err
	}
	if info.id == reference.id {
		return errors.New("portable backups require a separate PostgreSQL cluster for temporary decrypted fields")
	}
	if info.major != reference.major {
		return fmt.Errorf("the disposable backup cluster must use PostgreSQL major version %d", reference.major)
	}
	var privileged bool
	err = admin.QueryRow(ctx, "SELECT rolsuper FROM pg_roles WHERE rolname = current_user").Scan(&privileged)
	if err != nil || !privileged {
		return errors.New("the disposable cluster requires a staging superuser to restore and read all rows")
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	name := "maxx_backup_stage_" + hex.EncodeToString(random[:])
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier+" TEMPLATE template0"); err != nil {
		return fmt.Errorf("create disposable database %s: %w", name, err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, dropErr := admin.Exec(cleanup, "DROP DATABASE "+identifier+" WITH (FORCE)"); dropErr != nil {
			err = errors.Join(err, fmt.Errorf("could not remove sensitive staging database %s: %w", name, dropErr))
		}
	}()
	u.Path, u.RawPath = "/"+name, ""
	stagedDSN := u.String()
	db, err := pgx.Connect(ctx, stagedDSN)
	if err != nil {
		return errors.New("cannot connect to the new staging database")
	}
	defer db.Close(context.Background())
	return run(stagedDSN, db)
}

func copyDatabase(ctx context.Context, source, target string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	dump, err := databaseCommand(ctx, source, "pg_dump", "--format=custom", "--no-password", "--lock-wait-timeout=15000")
	if err != nil {
		return err
	}
	reader, err := dump.StdoutPipe()
	if err != nil {
		return err
	}
	if err := dump.Start(); err != nil {
		return fmt.Errorf("start PostgreSQL dump: %w", err)
	}
	restoreErr := restoreStream(ctx, target, reader)
	_ = reader.Close()
	if restoreErr != nil {
		cancel()
	}
	dumpErr := dump.Wait()
	if dumpErr != nil {
		dumpErr = fmt.Errorf("PostgreSQL source dump failed: %w", dumpErr)
	}
	return errors.Join(restoreErr, dumpErr)
}

func CreatePortable(ctx context.Context, source, dir string, opts PortableOptions, recipients []age.Recipient, signer ed25519.PrivateKey) (Archive, error) {
	if opts.StageURL == "" {
		return Archive{}, errors.New("DB_BACKUP_STAGE_DATABASE_URL is required for portable backups")
	}
	if len(recipients) == 0 || len(signer) != ed25519.PrivateKeySize {
		return Archive{}, errors.New("backup recipient and manifest signing key are required")
	}
	var fields *fieldcrypto.Ring
	var err error
	if opts.FieldKeysFile != "" {
		fields, err = fieldcrypto.Load(opts.FieldKeysFile)
		if err != nil {
			return Archive{}, err
		}
	}
	live, err := pgx.Connect(ctx, source)
	if err != nil {
		return Archive{}, errors.New("cannot connect to the backup source database")
	}
	info, err := inspectCluster(ctx, live)
	_ = live.Close(ctx)
	if err != nil {
		return Archive{}, err
	}
	var archive Archive
	snapshot := time.Now().UTC()
	err = onDisposableStage(ctx, opts.StageURL, info, func(stage string, conn *pgx.Conn) error {
		if err := copyDatabase(ctx, source, stage); err != nil {
			return err
		}
		kyc, err := fields.DecryptSnapshot(ctx, conn)
		if err != nil {
			return err
		}
		authenticators, err := transformAuthenticators(ctx, conn, opts.PortalKey, false)
		if err != nil {
			return err
		}
		archive, err = sealPortableArchive(dir, snapshot, recipients, signer, &PortableFields{KYC: kyc, Authenticators: authenticators}, func(w io.Writer) error {
			cmd, err := databaseCommand(ctx, stage, "pg_dump", "--format=custom", "--no-password", "--lock-wait-timeout=15000")
			if err != nil {
				return err
			}
			cmd.Stdout = w
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("dump portable recovery snapshot: %w", err)
			}
			return nil
		})
		return err
	})
	return archive, err
}

// Carry authenticator counters and IDs unchanged. Credentials are bound to
// their user ID and only decrypted on the isolated staging cluster.
func transformAuthenticators(ctx context.Context, conn *pgx.Conn, key string, encrypt bool) (bool, error) {
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT to_regclass('public.portal_authenticators') IS NOT NULL").Scan(&exists); err != nil || !exists {
		return false, err
	}
	var hasRows bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM public.portal_authenticators)").Scan(&hasRows); err != nil || !hasRows {
		return false, err
	}
	box, err := fieldcrypto.PortalCipher(key)
	if err != nil {
		return false, err
	}
	var cursor *int64
	for {
		rows, err := conn.Query(ctx, `SELECT user_id, secret FROM public.portal_authenticators
			WHERE $1::bigint IS NULL OR user_id > $1 ORDER BY user_id LIMIT 100`, cursor)
		if err != nil {
			return false, errors.New("read staged authenticator rows")
		}
		type item struct {
			id   int64
			data []byte
		}
		var batch []item
		for rows.Next() {
			var entry item
			if err := rows.Scan(&entry.id, &entry.data); err != nil {
				rows.Close()
				return false, errors.New("read staged authenticator credential")
			}
			batch = append(batch, entry)
		}
		rows.Close()
		if rows.Err() != nil {
			return false, errors.New("read staged authenticator rows")
		}
		if len(batch) == 0 {
			return true, nil
		}
		lastID := batch[len(batch)-1].id
		cursor = &lastID
		for _, entry := range batch {
			aad := fieldcrypto.PortalCredentialAAD(entry.id)
			value := entry.data
			if encrypt {
				if len(value) != 20 {
					return false, errors.New("portable authenticator credential is invalid")
				}
				value = box.Seal(nil, nil, value, aad)
			} else {
				value, err = box.Open(nil, nil, value, aad)
				if err != nil || len(value) != 20 {
					return false, errors.New("authenticator credential could not be decrypted")
				}
			}
			_, err = conn.Exec(ctx, "UPDATE public.portal_authenticators SET secret=$1 WHERE user_id=$2", value, entry.id)
			clear(entry.data)
			clear(value)
			if err != nil {
				return false, errors.New("write staged authenticator credential")
			}
		}
	}
}
