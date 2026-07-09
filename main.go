package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
	//"net/http"
	//"time"
)

const DefaultEndpoint = "http://localhost:3000/reboot"

func parseIds(args []string) []string {
	var serials []string

	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			if serial := strings.TrimSpace(part); serial != "" {
				serials = append(serials, serial)
			}
		}
	}
	return serials
}

func main() {
	endpoint := flag.String("endpoint", DefaultEndpoint, "reboot API endpoint")
	timeout := flag.Duration("timeout", 5*time.Second, "request timeout")

	flag.Parse()
	serials := parseIds(flag.Args())
	if len(serials) == 0 {
		fmt.Fprintln(os.Stderr, "err: provide atleast one server Id")
		os.Exit(2)
	}

	client := NewHttpClient(*endpoint, *timeout)
	rebootClient := NewRebootClient(client)
	for _, serial := range serials {
		result, err := rebootClient.Reboot(context.Background(), RebootRequest{Serial: serial})
		if err != nil {
			fmt.Printf("%s: failure (%s)\n", serial, err)
			continue
		}
		if result.Result == "success" {
			fmt.Printf("%s: success\n", serial)
			continue
		}

		if result.Reason == "" {
			fmt.Printf("%s: failure (unknown reason)\n", serial)
			continue
		}
		fmt.Printf("%s: failure (%s)\n", serial, result.Reason)
	}

}
