# Low-Level Design (LLD) in Go — OOP ও Struct Composition

Go-তে LLD মানে হলো পরিষ্কার **Domain Entities (`struct`)**, আচরণগত **Interfaces**, এবং কম্পোজিশনের মাধ্যমে এক্সটেনসিবল ডিজাইন।
- **ধাপসমূহ:** (১) Core Entities শনাক্ত করা, (২) Interfaces ও Contracts ঠিক করা, (৩) Concurrency Safety (`Mutex`/Channels) নিশ্চিত করা, (৪) Edge Cases হ্যান্ডেল করা।
