package main

import (
	"crypto/rand"
	"fmt"
	"os/exec"
	"strings"
)

func randomMAC() (string, error) {
	mac := make([]byte, 6)

	_, err := rand.Read(mac)
	if err != nil {
		return "", err
	}

	mac[0] = (mac[0] | 2) & 0xFE

	return fmt.Sprintf("%02X%02X%02X%02X%02X%02X",
		mac[0], mac[1], mac[2],
		mac[3], mac[4], mac[5]), nil
}

func main() {
	mac, err := randomMAC()
	if err != nil {
		panic(err)
	}

	fmt.Println("Generated MAC:", mac)

	adapterKey := `HKLM\SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}\0001`

	cmd := exec.Command(
		"reg",
		"add",
		adapterKey,
		"/v", "NetworkAddress",
		"/t", "REG_SZ",
		"/d", mac,
		"/f",
	)

	out, err := cmd.CombinedOutput()
	fmt.Println(strings.TrimSpace(string(out)))

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Registry updated. Disable and re-enable the adapter.")
}
