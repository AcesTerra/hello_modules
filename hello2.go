package hello_modules

import "fmt"

func Hello2(name string) string {
	message := fmt.Sprintf("Hello %v from Hello2", name)
	return message
}
