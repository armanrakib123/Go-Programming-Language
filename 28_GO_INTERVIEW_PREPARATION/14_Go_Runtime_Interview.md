# Go Runtime Interview Questions

1. **প্রশ্ন:** GMP মডেল সংক্ষেপে বলুন?  
   **উত্তর:** G (Goroutine), M (OS Thread), P (Logical Processor যার Run Queue আছে, `GOMAXPROCS`)। কোনো G ব্লকিং syscall-এ গেলে M আলাদা হয়ে যায় এবং P অন্য idle M নিয়ে বাকি G চালাতে থাকে (handoff)!
2. **প্রশ্ন:** নেটওয়ার্ক I/O কি OS থ্রেড ব্লক করে?  
   **উত্তর:** **না!** Netpoller (`epoll`/`kqueue`/`IOCP`) অ্যাসিঙ্ক্রোনাসভাবে রেডি সকেট দেখে কেবল G-কে runnable কিউতে ফিরিয়ে দেয়।
