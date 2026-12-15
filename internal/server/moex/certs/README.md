# Additional MOEX certificate authorities

Verified PEM CA certificates placed in this directory are embedded in the Go
binary and added to the system trust roots for the MOEX HTTP client only.
Only add certificates obtained from an authoritative source after independent
fingerprint verification. Do not add a private key.

## Russian Trusted Root CA

- Official download: https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt
  (the certificate source linked from https://www.gosuslugi.ru/crt).
- Certificate SHA-256 fingerprint:
  `D2:6D:2D:02:31:B7:C3:9F:92:CC:73:85:12:BA:54:10:35:19:E4:40:5D:68:B5:BD:70:3E:97:88:CA:8E:CF:31`.
- Independently cross-checked against the published fingerprints at
  https://developers.sber.ru/docs/en/smarthome/c2c/ca and
  https://crt.sh/?id=6316640888.
- Valid until 2032-02-27 21:04:15 UTC. Reverify the source and fingerprint
  before replacing this certificate, then rebuild the application.

This root is trusted only by the MOEX client in this application, not installed
into the system trust store. TLS certificate and hostname verification remain
enabled; redirects to other hosts are rejected.
