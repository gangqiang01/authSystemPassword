package main

import (
	"flag"
	"fmt"
	"github.com/msteinert/pam"
	"log"
	"os"
	"runtime"
)

var debug *int

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func authLinuxuser(service, user string) error {
	t, err := pam.StartFunc("", user, func(s pam.Style, msg string) (string, error) {
		return service, nil
	})
	if err != nil {
		return err
	}
	err = t.Authenticate(0)
	if err != nil {
		return err
	}
	if *debug == 1 {
		log.Println("Authentication succeeded!")
	}
	return nil
}

func main() {
	username := flag.String("username", "", "Input linux user name")
	password := flag.String("password", "", "Input linux user password")
	debug = flag.Int("d", 0, "Debug cmdline 0/1")
	flag.Parse()

	if *debug == 1 {
		log.Println("start debug...")
	}
	if runtime.GOOS != "linux" { // also can be specified to FreeBSD
		log.Println("PAM(Pluggable Authentication Modules) only works with Linux!!")
		os.Exit(1)
	}
	if err := authLinuxuser(*password, *username); err != nil {
		if *debug == 1 {
			log.Println("Unable to authenticate your password or username! Abort!")
		}
		fmt.Println(1)
	} else {
		if *debug == 1 {
			log.Println("username:", *username)
			log.Println("password:", *password)
		}
		fmt.Println(0)
	}
}
