package main

import (
	"github.com/efrainpb/go-eventcore/internal"
	"fmt"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered. Error:\n", r)
		}
	}()

	app.Init()
}
