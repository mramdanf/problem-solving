why this not compiled
```go
// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"sync"
)

func sendMail() {
	fmt.Println("Mail Sent")
}

func main() {
	var wg sync.WaitGroup
	wg.Add(2)

	go sendMail()

	go func() {
		wg.Done()
	}()

	wg.Wait()
	fmt.Println("worker finished")
}
```