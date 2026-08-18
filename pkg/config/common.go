package config

var configurations Config

type Config struct {
	App    App
	Server Server
	DB     DB
	Jwt    JWT
}

type App struct {
	Name string
}

type Server struct {
	Host string
	Port string
}

type DB struct {
	Username string
	Password string
	Host     string
	Port     string
	Name     string
}

type JWT struct {
	Access_Secret string
	Refresh_Secret string
}
