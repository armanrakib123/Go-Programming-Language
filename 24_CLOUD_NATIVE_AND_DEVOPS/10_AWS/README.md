# AWS Cloud Architecture for Go Services

- **Compute:** ECS Fargate, EKS (Kubernetes), AWS Lambda (`provided.al2023` কাস্টম Go রানটাইমে কোল্ড-স্টার্ট মাত্র ~30ms!)।
- **Data:** Amazon RDS (Postgres), ElastiCache (Redis), DynamoDB, S3।
- **Edge & Queue:** CloudFront CDN, ALB, SQS/SNS, IAM Least Privilege Roles (IRSA)।
