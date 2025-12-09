package utils

import (
	"bufio"
	"strings"

	"github.com/likexian/whois"
)

func GetWhois(host string) string {
	result, _ := whois.Whois(host)
	return result
}

// Extracts domain, owner, and expires fields from whois output
func ExtractWhoisFields(whoisOutput string) map[string]string {
	fields := map[string]string{}
	scanner := bufio.NewScanner(strings.NewReader(whoisOutput))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "domain:") {
			fields["domain"] = strings.TrimSpace(strings.TrimPrefix(line, "domain:"))
		}
		if strings.HasPrefix(line, "owner:") {
			fields["owner"] = strings.TrimSpace(strings.TrimPrefix(line, "owner:"))
		}
		if strings.HasPrefix(line, "expires:") {
			fields["expires"] = strings.TrimSpace(strings.TrimPrefix(line, "expires:"))
		}
	}
	return fields
}
