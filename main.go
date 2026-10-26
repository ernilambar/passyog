package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

// Passwords is the service the page calls: it generates passwords in Go,
// where crypto/rand lives, and hands them to the macOS clipboard.
type Passwords struct{}

// Generate builds a password from the options the page sends.
func (Passwords) Generate(opts PasswordOptions) (Password, error) {
	return generatePassword(opts)
}

// Copy puts text on the system clipboard.
func (Passwords) Copy(text string) error {
	return mygo.Clipboard.Write(transfer.TextData(text))
}

func main() {
	mygo.Bind(Passwords{})

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "Passyog",
			URL:             "/",
			Width:           500,
			Height:          760,
			MinWidth:        420,
			MinHeight:       620,
			UseContentSize:  true,
			TitleBarStyle:   mygo.TitleBarHiddenInset,
			BackgroundColor: "light-dark(#f4f4f7, #131316)",
			StateKey:        "main",
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
