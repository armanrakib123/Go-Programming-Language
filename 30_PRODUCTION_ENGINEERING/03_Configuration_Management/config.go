package configmgmt

import "errors"

type Config struct {
	Port  string
	DBURL string
}

func LoadFromLookup(getenv func(string) string) (Config, error) {
	port := getenv("PORT")
	if port == "" {
		port = "8080"
	}
	db := getenv("DATABASE_URL")
	if db == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	return Config{Port: port, DBURL: db}, nil
}
