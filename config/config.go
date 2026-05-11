package config

import "os"

var JwtSecret string
var Port string

func LoadConfig() {
	JwtSecret = os.Getenv("JWT_SECRET")
	Port = os.Getenv("PORT")
}
