---
title: "Storage"
---

clawhammer keeps Job logs, Artifacts and caches in a **blob store**. The default is the local filesystem (`<data>/blobs`). An S3-compatible store works for AWS S3, MinIO, Cloudflare R2, Backblaze B2 and Ceph RGW. The client is built in; no SDK or proxy is needed.

```toml
[storage]
kind = "s3"

[storage.s3]
endpoint  = "https://s3.eu-west-1.amazonaws.com"   # or http://minio:9000, https://<account>.r2.cloudflarestorage.com
bucket    = "clawhammer"
region    = "eu-west-1"                            # "auto" for R2
access_key = "…"
secret_key = "…"
path_style = true                                  # bucket in the path (MinIO, R2, B2); false for virtual-hosted AWS
prefix     = ""                                    # optional key prefix, so several instances can share a bucket
redirect_downloads = false                         # true: Artifact downloads answer 302 to a 5-minute presigned URL
```

Keep the keys out of the file with the environment: `CLAWHAMMER_STORAGE__S3__ACCESS_KEY` and `CLAWHAMMER_STORAGE__S3__SECRET_KEY`. Both are redacted in the effective-configuration view and the config dump.

## Notes

- Requests are signed with SigV4. Over HTTPS the payload is `UNSIGNED-PAYLOAD`; over plain HTTP the body is hashed. Uploads larger than 8 MiB use multipart in 8 MiB parts, one buffered at a time, and a failed upload is aborted so no partial object stays.
- Artifact downloads go **through the server** by default so permissions are enforced and nothing is exposed. With `redirect_downloads = true` the server redirects signed-in readers to a short-lived presigned URL instead; the bucket must then be reachable from users' browsers.
- Standalone Runners never see the bucket: they stream through the server.
- **Switching `kind` after data exists is not supported.** Existing logs and Artifacts stay in the old store and become unreadable; there is no migration tool yet.
- Give the credentials only `GetObject`, `PutObject`, `DeleteObject`, `ListBucket` and the multipart permissions on the bucket (and prefix).

| Symptom | Check |
|---|---|
| `SignatureDoesNotMatch` | Wrong keys or region; for R2 use `region = "auto"` and `path_style = true`. |
| Slow or failing large uploads | Check that the endpoint supports multipart and that proxies allow bodies of 8 MiB. |
| Logs or Artifacts vanished after changing `storage.kind` | They are still in the old store; switch back. |
