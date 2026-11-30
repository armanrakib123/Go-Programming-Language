# Secrets Management — কোডে কখনো Secret রাখবেন না!

1. Git-এ `.env` বা API Key কমিট করা নিষিদ্ধ (`.gitignore` + `gitleaks` pre-commit hook ব্যবহার করুন)।
2. প্রোডাকশনে Environment Variables, AWS Secrets Manager, GCP Secret Manager, বা HashiCorp Vault ব্যবহার করুন।
3. লগে কখনো `Authorization`, `password`, বা `token` প্রিন্ট করবেন না (`slog.LogValuer` দিয়ে ফিল্ড redact/mask করুন)।
4. নিয়মিত **Secret Rotation** ও **Least Privilege IAM** অনুসরণ করুন।
