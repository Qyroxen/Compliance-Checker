package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Check struct {
	ID       string
	Name     string
	Severity string
	Pattern  string
}

func main() {
	checks := []Check{
		{"PCI-001", "No hardcoded passwords", "HIGH", "password"},
		{"PCI-002", "No credit card patterns", "CRITICAL", "4[0-9]{12}"},
		{"SOC-001", "Audit logging present", "MEDIUM", "log"},
		{"GDPR-001", "No plain PII in logs", "HIGH", "email"},
		{"HIPAA-001", "No patient data in comments", "CRITICAL", "patient"},
	}
	if len(os.Args) < 2 {
		fmt.Println("Usage: compliance-checker <file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	var violations int
	scanner := bufio.NewScanner(f)
	ln := 0
	for scanner.Scan() {
		ln++
		line := strings.ToLower(scanner.Text())
		for _, c := range checks {
			if strings.Contains(line, strings.ToLower(c.Pattern)) {
				fmt.Printf("  [%s] %s (%s) at line %d\n", c.Severity, c.Name, c.ID, ln)
				violations++
			}
		}
	}
	fmt.Printf("\nCompliance scan: %d violations found in %d lines\n", violations, ln)
}