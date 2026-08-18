package config

import "profas/pkg/env"

func Set() *Config {

	cfg := Config{
		App: App{
			Name: env.GetString("APP_NAME", "ProFAS"),
		},
		Server: Server{
			Host: env.GetString("SERVER_HOST", "localhost"),
			Port: env.GetString("SERVER_PORT", "8000"),
		},
		DB: DB{
			Username: env.GetString("DB_USERNAME", "admin"),
			Password: env.GetString("DB_PASSWORD", "password"),
			Host:     env.GetString("DB_HOST", "localhost"),
			Port:     env.GetString("DB_PORT", "3306"),
			Name:     env.GetString("DB_NAME", "profas"),
		},
		Jwt: JWT{
			Access_Secret: env.GetString("JWT_ACCESS_SECRET", "mysecretkey"),
			Refresh_Secret: env.GetString("JWT_REFRESH_SECRET", "myrefreshkey"),
		},
	}
	configurations = cfg
	return &cfg
}
