// Copyright 2019 Drone.IO Inc. All rights reserved.
// Use of this source code is governed by the Polyform License
// that can be found in the LICENSE file.

package service

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/kardianos/service"
)

const (
	// DefaultName is the default service name.
	DefaultName = "drone-runner-exec"

	// DefaultDesc is the default service description.
	DefaultDesc = "Drone Exec Runner"
)

// Config configures the service.
type Config struct {
	Name       string // service name
	Desc       string // service description
	Username   string // service username (windows only)
	Password   string // service password (windows only)
	ConfigFile string // service configuration file path
}

// New creates and configures a new service.
func New(conf Config) (service.Service, error) {
	config := &service.Config{
		Name:        conf.Name,
		DisplayName: conf.Name,
		Description: conf.Desc,
		Arguments:   []string{"service", "run", "--config", conf.ConfigFile},
	}

	switch runtime.GOOS {
	case "darwin":
		userService := os.Getuid() != 0
		config.Option = service.KeyValue{
			"KeepAlive":   true,
			"RunAtLoad":   true,
			"UserService": userService,
		}
		// launchd writes the process stdout and stderr to a file.
		// without this the files default to the home directory of
		// the user that installed the service.
		if dir := logDir(userService); dir != "" {
			config.Option["LogDirectory"] = dir
		}
	case "windows":
		if conf.Username != "" {
			config.UserName = conf.Username
			config.Option = service.KeyValue{
				"Password": conf.Password,
			}
		}
	}

	m := new(manager)
	return service.New(m, config)
}

// helper function returns the directory that launchd should use
// for the service stdout and stderr files. it returns an empty
// string to fall back to the library default.
func logDir(userService bool) string {
	if !userService {
		return "/var/log"
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "Logs")
}
