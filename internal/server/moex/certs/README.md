# Additional MOEX certificate authorities

Verified PEM CA certificates placed in this directory are embedded in the Go
binary and added to the system trust roots for the MOEX HTTP client only.
Only add certificates obtained from an authoritative source after independent
fingerprint verification. Do not add a private key.
