package main

import "fmt"

// Version is replaced by CI before building in .travis.yml.
const Version = "v39.5.4"

func runVersionCommand() {
	fmt.Println(Version)
}
