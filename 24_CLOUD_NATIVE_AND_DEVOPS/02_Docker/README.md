# Multi-Stage Docker Build for Go (~15 MB Production Image!)

Go স্ট্যাটিক বাইনারি তৈরি করে (`CGO_ENABLED=0`), তাই Multi-stage build দিয়ে `golang:1.26-alpine` থেকে কম্পাইল করে `gcr.io/distroless/static-debian12:nonroot` ইমেজে মাত্র ১০–১৫ MB কন্টেইনার বানানো যায়!
