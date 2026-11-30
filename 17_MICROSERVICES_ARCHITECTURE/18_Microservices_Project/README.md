# Microservices Project — Saga Orchestrator (Order -> Inventory -> Payment)

এই মিনি প্রজেক্টে দেখানো হয়েছে কীভাবে একটি Saga Orchestrator ধাপে ধাপে Inventory ও Payment চালায়, এবং Payment ব্যর্থ হলে স্বয়ংক্রিয়ভাবে **Compensating Transaction** (`ReleaseInventory`) চালিয়ে সিস্টেমকে সামঞ্জস্যপূর্ণ রাখে।
টেস্ট রান: `go test -v ./17_MICROSERVICES_ARCHITECTURE/18_Microservices_Project`
