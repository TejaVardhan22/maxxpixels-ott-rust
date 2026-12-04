package fieldcrypto

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

type ColumnResult struct {
	Table   string `json:"table"`
	Column  string `json:"column"`
	Updated int    `json:"updated"`
}

func columnType(ctx context.Context, conn *pgx.Conn, table, field string) (string, error) {
	var typ *string
	err := conn.QueryRow(ctx, `SELECT (SELECT data_type FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2)`, table, field).Scan(&typ)
	if err != nil || typ == nil {
		return "", err
	}
	return *typ, nil
}

// Prepare widens only protected character columns that need space for ciphertext.
func Prepare(ctx context.Context, conn *pgx.Conn) error {
	for table, fields := range Fields {
		for _, field := range fields {
			typ, err := columnType(ctx, conn, table, field)
			if err != nil {
				return err
			}
			switch typ {
			case "", "text":
				continue
			case "character varying", "character":
			default:
				return fmt.Errorf("unsupported type for %s.%s: %s", table, field, typ)
			}
			qualified := pgx.Identifier{"public", table}.Sanitize()
			column := pgx.Identifier{field}.Sanitize()
			tx, err := conn.Begin(ctx)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '5s'"); err == nil {
				_, err = tx.Exec(ctx, "ALTER TABLE "+qualified+" ALTER COLUMN "+column+" TYPE text")
				if err == nil {
					err = tx.Commit(ctx)
				}
				if err != nil {
					_ = tx.Rollback(ctx)
					return WithColumnError(table, field, err)
				}
			} else {
				_ = tx.Rollback(ctx)
				return err
			}
		}
	}
	return nil
}

// Rekey verifies old ciphertext before writing replacements. Each batch is
// independently atomic, so rerunning after an interruption is safe.
func (r *Ring) Rekey(ctx context.Context, conn *pgx.Conn) ([]ColumnResult, error) {
	var results []ColumnResult
	for table, fields := range Fields {
		for _, field := range fields {
			typ, err := columnType(ctx, conn, table, field)
			if err != nil {
				return results, err
			}
			if typ == "" {
				continue
			}
			if typ != "text" {
				return results, fmt.Errorf("prepare %s.%s for ciphertext before rotating keys", table, field)
			}
			result := ColumnResult{Table: table, Column: field}
			qualified := pgx.Identifier{"public", table}.Sanitize()
			column := pgx.Identifier{field}.Sanitize()
			for {
				count, err := r.transformBatch(ctx, conn, qualified, column, table, field, false)
				result.Updated += count
				if err != nil {
					return append(results, result), WithColumnError(table, field, err)
				}
				if count == 0 {
					break
				}
			}
			results = append(results, result)
		}
	}
	return results, nil
}

// DecryptSnapshot is used only against a disposable backup database. It never
// receives the source database connection and preserves NULLs and empty values.
// It reports whether any values in the protected columns need sealing on restore.
func (r *Ring) DecryptSnapshot(ctx context.Context, conn *pgx.Conn) (bool, error) {
	protected := false
	for table, fields := range Fields {
		for _, field := range fields {
			typ, err := columnType(ctx, conn, table, field)
			if err != nil {
				return false, err
			}
			if typ == "" {
				continue
			}
			qualified := pgx.Identifier{"public", table}.Sanitize()
			column := pgx.Identifier{field}.Sanitize()
			for {
				count, err := r.transformBatch(ctx, conn, qualified, column, table, field, true)
				if err != nil {
					return false, WithColumnError(table, field, err)
				}
				if count == 0 {
					break
				}
				protected = true
			}
			if !protected {
				err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM "+qualified+" WHERE "+column+" <> '')").Scan(&protected)
				if err != nil {
					return false, WithColumnError(table, field, err)
				}
			}
		}
	}
	return protected, nil
}

func (r *Ring) transformBatch(ctx context.Context, conn *pgx.Conn, qualified, column, table, field string, decrypt bool) (int, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SET LOCAL lock_timeout = '5s'"); err != nil {
		return 0, err
	}
	predicate := "starts_with(" + column + ", $1)"
	marker := "maxx:"
	if !decrypt {
		predicate = column + " <> '' AND NOT " + predicate
		marker = r.ActivePrefix()
	}
	rows, err := tx.Query(ctx, "SELECT id,"+column+" FROM "+qualified+" WHERE "+predicate+" ORDER BY id LIMIT 100 FOR UPDATE", marker)
	if err != nil {
		return 0, err
	}
	type update struct {
		id    int64
		value string
	}
	var pending []update
	for rows.Next() {
		var id int64
		var value string
		if err := rows.Scan(&id, &value); err != nil {
			rows.Close()
			return 0, err
		}
		if r == nil {
			rows.Close()
			return 0, fmt.Errorf("the database field keyring is required")
		}
		plaintext, err := r.Open(table, field, value)
		if err != nil {
			rows.Close()
			return 0, err
		}
		if decrypt {
			if strings.HasPrefix(plaintext, "maxx:") {
				rows.Close()
				return 0, fmt.Errorf("protected field decodes to a reserved prefix")
			}
			pending = append(pending, update{id, plaintext})
		} else {
			pending = append(pending, update{id, r.Seal(table, field, plaintext)})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, change := range pending {
		if _, err := tx.Exec(ctx, "UPDATE "+qualified+" SET "+column+" = $1 WHERE id = $2", change.value, change.id); err != nil {
			if decrypt {
				return 0, errors.New("could not write the decrypted value to the staging database")
			}
			return 0, err
		}
	}
	return len(pending), tx.Commit(ctx)
}

type VerificationResult struct {
	Table    string `json:"table"`
	Column   string `json:"column"`
	Legacy   int    `json:"legacy"`
	Active   int    `json:"active"`
	Previous int    `json:"previous"`
}

// VerifyColumns checks readability and key coverage without returning sensitive values.
func (r *Ring) VerifyColumns(ctx context.Context, conn *pgx.Conn) ([]VerificationResult, error) {
	var results []VerificationResult
	for table, fields := range Fields {
		for _, field := range fields {
			typ, err := columnType(ctx, conn, table, field)
			if err != nil {
				return results, err
			}
			if typ == "" {
				continue
			}
			result := VerificationResult{Table: table, Column: field}
			qualified := pgx.Identifier{"public", table}.Sanitize()
			column := pgx.Identifier{field}.Sanitize()
			rows, err := conn.Query(ctx, "SELECT "+column+" FROM "+qualified+" WHERE "+column+" <> ''")
			if err != nil {
				return results, err
			}
			for rows.Next() {
				var value string
				if err := rows.Scan(&value); err != nil {
					rows.Close()
					return results, err
				}
				if !strings.HasPrefix(value, "maxx:") {
					result.Legacy++
					continue
				}
				if _, err := r.Open(table, field, value); err != nil {
					rows.Close()
					return results, WithColumnError(table, field, err)
				}
				if strings.HasPrefix(value, r.ActivePrefix()) {
					result.Active++
				} else {
					result.Previous++
				}
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return results, err
			}
			results = append(results, result)
		}
	}
	return results, nil
}
