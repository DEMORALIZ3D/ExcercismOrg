// Package twofer should have a package comment that summarizes what it's about.
// https://golang.org/doc/effective_go.html#commentary
package twofer
import "fmt"

// ShareWith should have a comment documenting it.
func ShareWith(name string) string {
	var noun = "you"
	if(len(name) > 0) {
		noun = name
	}
	return fmt.Sprintf("One for %s, one for me.", noun)
}
