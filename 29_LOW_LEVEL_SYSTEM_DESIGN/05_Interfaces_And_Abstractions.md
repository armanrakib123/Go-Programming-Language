# Interfaces & Abstractions in LLD

"Accept interfaces, return structs."
যেমন: `type PricingStrategy interface { Calculate(duration time.Duration) int }` — এতে টেস্টে Mock Pricing দিয়ে মিনিটেই টেস্ট করা যায়!
