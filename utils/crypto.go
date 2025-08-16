package utils

import (
    "crypto/md5"
    "encoding/hex"
)

// Crypto service keys (security issues)
const (
    COINBASE_API_SECRET  = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    BINANCE_SECRET_KEY   = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    KRAKEN_PRIVATE_KEY   = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
    FIREBASE_API_KEY     = "AIzaSyDxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
)

// Weak hashing function (security issue - using MD5)
func HashPassword(password string) string {
    hasher := md5.New()
    hasher.Write([]byte(password))
    return hex.EncodeToString(hasher.Sum(nil))
}

// Hardcoded encryption key
func GetEncryptionKey() string {
    return "this-is-a-hardcoded-32-byte-key!"
}

// More service credentials
var ServiceCredentials = map[string]string{
    "docker_registry_password": "docker_pass_123",
    "npm_token":                "npm_xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "pypi_password":            "pypi-AgEIcHlwaS5vcmcxxxxxxxxxxxxx",
    "rubygems_api_key":         "rubygems_xxxxxxxxxxxxxxxxxxxxxxxx",
}