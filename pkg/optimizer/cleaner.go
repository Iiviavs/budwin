package optimizer

import (
	"errors"
	"os/exec"
	"strings"
	"syscall"

	"github.com/Iiviavs/budwin/pkg/storage"
)

const (
	GuidBalanced        = "381b4222-f694-41f0-9685-ff5bb260df2e"
	GuidHighPerformance = "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c"
)

func CleanTempFiles() (float64, error) { return storage.CleanTemporaryFiles(), nil }

func FlushDNS() error {
	cmd := exec.Command("ipconfig", "/flushdns")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func SetPowerPlan(plan string) error {
	gameSession.mu.Lock()
	defer gameSession.mu.Unlock()
	if gameSession.snapshot != nil {
		return errors.New("restore Game Boost before changing the power plan")
	}
	guid := GuidBalanced
	switch plan {
	case "Balanced":
	case "High Performance":
		guid = GuidHighPerformance
	default:
		return errors.New("unknown power plan")
	}
	return activatePowerGUID("{" + guid + "}")
}

func GetActivePowerPlan() string {
	guid, err := activePowerGUID()
	if err != nil {
		return "Unavailable"
	}
	switch strings.ToLower(guid) {
	case "{" + GuidBalanced + "}":
		return "Balanced"
	case "{" + GuidHighPerformance + "}":
		return "High Performance"
	default:
		return guid
	}
}
