package tests

import (
	"reflect"
	"testing"

	"github.com/kuberly/go-bitbucket"
)

func TestClientNewBasicAuth(t *testing.T) {

	c, err := bitbucket.NewBasicAuth(t.Context(), "example", "password")
	if err != nil {
		t.Error(err)
	}

	r := reflect.ValueOf(c)

	if r.Type().String() != "*bitbucket.Client" {
		t.Error("Unknown error by `NewBasicAuth`.")
	}
}
