//go:build unix

package adb

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheReasonOfAFailedInstallationIsOnlyItsCode(t *testing.T) {
	t.Parallel()
	for output, want := range map[string]string{
		"Performing Streamed Install\nSuccess\n": "",
		"Performing Streamed Install\nadb: failed to install /tmp/secret/build.apk: Failure [INSTALL_FAILED_UPDATE_INCOMPATIBLE: Existing package com.example.shop signatures do not match newer version; ignoring!]": "INSTALL_FAILED_UPDATE_INCOMPATIBLE",
		"Failure [INSTALL_PARSE_FAILED_NO_CERTIFICATES: Failed to collect certificates from /data/app/vmdl1.tmp/base.apk]":                                                                                            "INSTALL_PARSE_FAILED_NO_CERTIFICATES",
		"adb: device offline": nodelink.UnknownInstallProblem,
		"":                    nodelink.UnknownInstallProblem,
	} {
		if got := problemOf(nodelink.ADBResult{Output: output}); got != want {
			t.Errorf("problemOf(%q) = %q, want %q", output, got, want)
		}
	}
	if got := problemOf(nodelink.ADBResult{Output: "Success", ExitCode: 1}); got != nodelink.UnknownInstallProblem {
		t.Errorf("a failed command counts as %q", got)
	}
}
