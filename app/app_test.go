package app

import (
	"os"
	"testing"

	"github.com/natserract/mini-evv-logger/pkg/testutil"
)

func TestMain(m *testing.M) {
	code := m.Run()
	testutil.TeardownTestDB()
	os.Exit(code)
}
