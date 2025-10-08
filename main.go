// MIT License

// Copyright (c) 2025 Lars Lehtonen

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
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
