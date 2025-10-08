package main

import (
	"fmt"
	"log"
	"os"

	"github.com/enetx/g"
	"github.com/enetx/surf"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("feedaround requires a URL as its argument")
	}
	u := g.String(os.Args[1])

	surfClient := surf.NewClient().
		Builder().
		Impersonate().FireFox().
		Session().
		Build()

	req := surfClient.Get(u)
	resp := req.Do()
	if !resp.IsOk() {
		log.Fatalf("surfClient.Get(): %s", resp.Err())
	}
	fmt.Println(string(resp.Ok().Body.String()))
}
