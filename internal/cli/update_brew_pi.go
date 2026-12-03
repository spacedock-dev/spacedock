// ABOUTME: Pi packages of Homebrew extensions during `spacedock update`: skip a failed
// ABOUTME: repair, and never move a package pinned to a release tag back to an older one.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// installBrewPiExtensions installs the Pi packages of the Homebrew extensions whose
// repair or host refresh did not fail. A package the listing would move back to an
// older release is left where it is, with the same rule repairCanAdvance applies to
// the Homebrew program and host plugins.
func installBrewPiExtensions(piOps piRuntimeOps, pi *piUpdate, stdout io.Writer, exts []extension, brewErrors map[string]error) {
	var wanted []extension
	for _, ext := range exts {
		if ext.piTitle != "" && brewErrors[ext.name] == nil {
			wanted = append(wanted, ext)
		}
	}
	if len(wanted) == 0 {
		return
	}
	listing, err := piOps.ReadExtensionListing(extensionMarketplaceSource())
	if err == nil {
		wanted = slices.DeleteFunc(wanted, func(ext extension) bool {
			held := piPackageCanAdvance(listing, pi.agentDir, pi.home, ext)
			if held != nil {
				fmt.Fprintf(stdout, "spacedock update: %v, so it was left unchanged\n", held)
			}
			return held != nil
		})
	}
	installPiExtensions(piListingSnapshot{piOps, listing, err}, pi.agentDir, stdout, wanted)
}

// piPackageCanAdvance compares ext's registered Pi package against the listing's
// release. Only a release tag can be compared: a package on a branch or unpinned, or a
// listing without an X.Y.Z version, moves to the listing's pin as before.
func piPackageCanAdvance(listing []byte, agentDir, home string, ext extension) error {
	_, ref, ok := piRegisteredPackage(agentDir, home, ext.name)
	installed, tagged := strings.CutPrefix(ref, "v")
	if !ok || !tagged || !stableRepairVersion.MatchString(installed) {
		return nil
	}
	var l struct {
		Plugins []struct{ Name, Version string }
	}
	if json.Unmarshal(listing, &l) != nil {
		return nil
	}
	for _, p := range l.Plugins {
		if p.Name == ext.name && stableRepairVersion.MatchString(p.Version) {
			return repairCanAdvance(ext.name, "the "+ext.name+" Pi package", installed, p.Version)
		}
	}
	return nil
}

// piListingSnapshot answers ReadExtensionListing with one earlier read, so the
// downgrade check and the install act on the same listing.
type piListingSnapshot struct {
	piRuntimeOps
	listing []byte
	err     error
}

func (s piListingSnapshot) ReadExtensionListing(string) ([]byte, error) {
	return s.listing, s.err
}
