package constants

import (
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
	"github.com/joho/godotenv"
	"os"
)

type Environment struct {
	Log logcontract.Logger
}

func (e Environment) Load() {
	env := os.Getenv("ENV")
	if env == "" {
		if err := godotenv.Load(); err != nil {
			e.Log.Error("Error loading .env file: " + err.Error())
		}
	}
}
