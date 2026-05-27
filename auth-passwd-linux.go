package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/msteinert/pam"
)

var debug *int

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func authLinuxuser(pamService, user, password string) error {
	t, err := pam.StartFunc(pamService, user, func(s pam.Style, msg string) (string, error) {
		switch s {
		case pam.PromptEchoOff, pam.PromptEchoOn:
			return password, nil
		default:
			return "", nil
		}
	})
	if err != nil {
		return err
	}
	if err = t.Authenticate(0); err != nil {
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
	service := flag.String("service", "login", "PAM service name (e.g. login, sshd, su)")
	debug = flag.Int("d", 0, "Debug cmdline 0/1")
	flag.Parse()

	if *debug == 1 {
		log.Println("start debug...")
	}
	if runtime.GOOS != "linux" {
		log.Println("PAM(Pluggable Authentication Modules) only works with Linux!!")
		os.Exit(1)
	}
	if err := authLinuxuser(*service, *username, *password); err != nil {
		if *debug == 1 {
			log.Println("Unable to authenticate your password or username! " + err.Error())
		}
		fmt.Println(1)
	} else {
		if *debug == 1 {
			log.Println("username:", *username)
		}
		fmt.Println(0)
	}
}
