package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type TestCase struct {
	Path         string
	ExpectedCode int
	Name         string
	Order        int
}

func main() {
	compilerPath := flag.String("compiler", "", "Path to the boq compiler")
	suitePath := flag.String("suite", "", "Path to the test suite")
	flag.Parse()

	if *compilerPath == "" || *suitePath == "" {
		log.Fatal("Both --compiler and --suite flags are required")
	}

	// Verify compiler exists
	if _, err := os.Stat(*compilerPath); os.IsNotExist(err) {
		log.Fatalf("Compiler not found at path: %s", *compilerPath)
	}

	// Collect test cases
	testCases, err := collectTestCases(*suitePath)
	if err != nil {
		log.Fatalf("Failed to collect test cases: %v", err)
	}

	if len(testCases) == 0 {
		log.Fatal("No test cases found in suite")
	}

	// Run tests and track failures
	failed := false
	for _, tc := range testCases {
		fmt.Printf("Running test case: %s (expected code: %d)\n", tc.Name, tc.ExpectedCode)

		cmd := exec.Command(*compilerPath, tc.Path)
		err := cmd.Run()

		exitCode := 0
		if err != nil {
			if exitError, ok := err.(*exec.ExitError); ok {
				exitCode = exitError.ExitCode()
			} else {
				log.Printf("Failed to run test %s: %v", tc.Name, err)
				failed = true
				continue
			}
		}

		if exitCode != tc.ExpectedCode {
			fmt.Printf("❌ Test %s failed: expected exit code %d, got %d\n",
				tc.Name, tc.ExpectedCode, exitCode)
			failed = true
		} else {
			fmt.Printf("✅ Test %s passed\n", tc.Name)
		}
	}

	if failed {
		os.Exit(1)
	}
}

func collectTestCases(suitePath string) ([]TestCase, error) {
	var cases []TestCase

	err := filepath.Walk(suitePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".boq") {
			basename := filepath.Base(path)
			parts := strings.Split(basename, "-")

			if len(parts) < 3 {
				return fmt.Errorf("invalid test case filename format: %s", basename)
			}

			order, err := strconv.Atoi(parts[0])
			if err != nil {
				return fmt.Errorf("invalid order number in filename: %s", basename)
			}

			expectedCode, err := strconv.Atoi(strings.TrimSuffix(parts[len(parts)-1], ".boq"))
			if err != nil {
				return fmt.Errorf("invalid expected code in filename: %s", basename)
			}

			cases = append(cases, TestCase{
				Path:         path,
				ExpectedCode: expectedCode,
				Name:         strings.Join(parts[1:len(parts)-1], "-"),
				Order:        order,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return cases, nil

}
