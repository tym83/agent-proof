// Command advisory is a fixture for the advisory-mode test of agent-proof
// (.github/workflows/advisory-test.yml). It has a lint finding and a call to
// a vulnerable function on purpose; do not fix them.
package main

import (
	"fmt"
	"os"

	"golang.org/x/text/language"
)

func main() {
	tag, _ := language.Parse("en-US")
	fmt.Println(tag)
	os.Remove("advisory.tmp")
}
