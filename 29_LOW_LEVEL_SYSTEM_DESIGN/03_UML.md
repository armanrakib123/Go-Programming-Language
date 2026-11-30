# UML & Class Diagrams for Go Engineers

```mermaid
classDiagram
    class ParkingLot {
        +Park(Vehicle) Ticket
        +Unpark(Ticket) int
    }
    class Spot {
        +ID string
        +Size VehicleSize
        +Occupied bool
    }
    ParkingLot "1" *-- "*" Spot : contains
```
ইন্টারভিউতে কোড লেখার আগে ২ মিনিটে Entities ও তাদের সম্পর্ক (`has-a`, `uses-a`) এঁকে নিন।
