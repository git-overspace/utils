package lifecycle_test

import (
	"context"
	"fmt"
	"net/http"

	"git.overspace/utils/lifecycle"
)

func ExampleClosable() {
	var component lifecycle.Closable = &http.Server{}
	err := component.Shutdown(context.Background())
	fmt.Println(err)

	// Output: <nil>
}

func ExampleLifeCycle() {
	var manager lifecycle.LifeCycle
	server := &http.Server{}
	fmt.Println(manager.Shutdown(context.Background(), server))
	fmt.Println(manager.Close(server))

	// Output:
	// <nil>
	// <nil>
}
