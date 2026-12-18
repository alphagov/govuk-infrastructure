package main

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestHandlerIntegration(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Concourse User Provisioner Integration Suite")
}
