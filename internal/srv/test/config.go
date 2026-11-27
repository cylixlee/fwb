package test

import (
	"maps"
	"slices"
)

// Config is an in-memory domain.ConfigStore.
type Config struct {
	Values map[string]string
	Origin string
	File   string
}

// NewConfig returns a Config preloaded with alternating key/value pairs.
func NewConfig(kv ...string) *Config {
	c := &Config{Values: map[string]string{}, File: "/config/fwb/config.json"}
	for i := 0; i+1 < len(kv); i += 2 {
		c.Values[kv[i]] = kv[i+1]
	}
	return c
}

func (c *Config) Get(key string) string { return c.Values[key] }

func (c *Config) Set(key, value string) error {
	c.Values[key] = value
	return nil
}

func (c *Config) Unset(key string) error {
	delete(c.Values, key)
	return nil
}

func (c *Config) All() map[string]string { return maps.Clone(c.Values) }

func (c *Config) Keys() []string { return slices.Sorted(maps.Keys(c.Values)) }

// Source reports Origin for every key: Config models no per-key provenance.
func (c *Config) Source(string) string { return c.Origin }

func (c *Config) Path() string { return c.File }
