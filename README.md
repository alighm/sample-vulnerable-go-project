# Vulnerable Go API - Security Testing Project

## ⚠️ WARNING
This project contains INTENTIONALLY VULNERABLE code for security scanner testing purposes only.
DO NOT deploy this code to production or use any of these patterns in real applications.

## Purpose
This project is designed to test security scanning tools and contains various security vulnerabilities including:
- Hardcoded credentials and API keys
- SQL injection vulnerabilities
- Weak cryptography
- Exposed private keys
- Cloud service credentials
- Database connection strings with passwords

## Setup
1. Run `go mod tidy` to install dependencies
2. Use your security scanner to detect vulnerabilities
3. Never use this code in production!

## Security Issues Present
- Hardcoded passwords in multiple files
- API keys and tokens exposed in source code
- SQL injection in user handlers
- MD5 password hashing (weak)
- Private keys committed to source
- Environment variables with secrets
- Database URLs with embedded credentials

## Testing
This project is meant ONLY for testing security scanners.