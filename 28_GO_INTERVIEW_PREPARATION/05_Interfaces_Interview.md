# Interfaces Interview Questions

1. **প্রশ্ন:** Typed-nil pitfall কী?  
   **উত্তর:** `var err *MyErr = nil; return err` যখন রিটার্ন টাইপ `error`, তখন interface-এ `(type=*MyErr, val=nil)` বসে; ফলে `if err != nil` সত্য হয়ে যায়! সমাধান: সরাসরি `return nil`।
2. **প্রশ্ন:** Value receiver বনাম Pointer receiver ও Method Set নিয়ম?  
   **উত্তর:** Value `T` কেবল value-receiver মেথড রাখে; Pointer `*T` value + pointer উভয় মেথড রাখে।
3. **প্রশ্ন:** Compile-time interface check কীভাবে লেখা হয়?  
   **উত্তর:** `var _ io.Reader = (*MyReader)(nil)`।
