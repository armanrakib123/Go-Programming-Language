# Alerting & Burn-Rate Alerts (Google SRE Approach)

- **Symptom-based Alerting:** CPU ৭০% হওয়ার ওপর পেজার অ্যালার্ট দেবেন না; ইউজার ক্ষতিগ্রস্ত হচ্ছে কিনা (**5xx Error Budget Burn Rate** বা **p99 Latency > SLO**) তার ওপর অ্যালার্ট দিন!
- **Runbooks:** প্রতিটি অ্যালার্টের সাথে একটি Runbook লিংক দিন (কীভাবে ডায়াগনসিস ও রোলব্যাক করতে হবে)।
