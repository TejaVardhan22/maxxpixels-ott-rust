package backup

import (
	"context"
	"errors"
	"os"
	"strings"
)

func Directory() string {
	if path := strings.TrimSpace(os.Getenv("DB_BACKUP_DIR")); path != "" {
		return path
	}
	return "/app/data/backups"
}

func BunnyFromEnvironment(publicZone string) (*Bunny, error) {
	zone := strings.TrimSpace(os.Getenv("BACKUP_BUNNY_ZONE"))
	host := strings.TrimSpace(os.Getenv("BACKUP_BUNNY_HOST"))
	key := strings.TrimSpace(os.Getenv("BACKUP_BUNNY_ACCESS_KEY"))
	if zone == "" && host == "" && key == "" {
		return nil, nil
	}
	return NewBunny(host, zone, key, publicZone)
}

func CreateFromEnvironment(ctx context.Context) (Archive, error) {
	dsn := strings.TrimSpace(os.Getenv("DB_BACKUP_DATABASE_URL"))
	if dsn == "" {
		return Archive{}, errors.New("set DB_BACKUP_DATABASE_URL to a dedicated database backup connection")
	}
	recipients, err := ReadRecipients(os.Getenv("DB_BACKUP_RECIPIENTS_FILE"))
	if err != nil {
		return Archive{}, err
	}
	signer, err := ReadSigningKey(os.Getenv("DB_BACKUP_SIGNING_KEY_FILE"))
	if err != nil {
		return Archive{}, err
	}
	defer clear(signer)
	switch strings.TrimSpace(os.Getenv("DB_BACKUP_MODE")) {
	case "physical":
		return Create(ctx, dsn, Directory(), recipients, signer)
	case "", "portable":
		return CreatePortable(ctx, dsn, Directory(), portableOptionsFromEnvironment(), recipients, signer)
	default:
		return Archive{}, errors.New("DB_BACKUP_MODE must be portable or physical")
	}
}
