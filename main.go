// Command sms-fake stands in for an SMS gateway in local development: it keeps the messages it is given and
// shows them on a page. Nothing is sent to anyone.
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	srv := &http.Server{Addr: ":8082", Handler: (&gateway{}).handler(), ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, "sms-fake:", err)
		os.Exit(1)
	}
}
