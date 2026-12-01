package config

import shared "github.com/Saperart/Systems-Engineering-Course/task6/pkg/config"

type Config struct {
	DatabaseURL string
	RPCListen   string
}

func Load() Config {
	return Config{
		DatabaseURL: shared.Env("DATABASE_URL", ""),
		RPCListen:   shared.Env("RPC_LISTEN", "127.0.0.1:50051"),
	}
}
