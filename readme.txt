go run main.go
- ใช้ run file main.go

go build main.go
- run แล้วจะได้ไฟล์ .exe

nodemon --exec go run main.go --signal SIGTERM
- เราสามารถใช้คำสั่งนี้เพื่อดักจับการเปลี่ยนแปลงของไฟล์และรันไฟล์ใหม่ทุกครั้งที่เปลี่ยนเพื่อประหยัดเวลาในการพิมพ์ go run

go mod init github.com/...
- จริงใช้ go mod init ชื่อ จะได้ไฟล์ go.mod มาเปรียบเหมือน package ที่ดูว่าเราลง dependency อะไรไว้บ้าง

go get <link>
-ใช้ลง dependency ที่ต้องการเช่น go get github.com/google/uuid จะได้ตัว UUID มาและนำมา import ใช้

go list -m all
- เช็คว่าเรามี dependency อะไรไว้บ้าง

สร้าง folder แล้วใช้
"github.com/Nuttph/Go-Went-Gone/nuttaphon"
เพื่อ import function ต่างๆจาก folder nuttaphon วิธีเรียกใช้ก็ใช้ nuttaphon.ชื่อfunction

การสร้าง public function ตัวแรกตัวใหญ่เช่น SayHello()
สร้าง private function ตัวแรกเป็นตัวเล็กเช่น sayHello()

folder internal ที่อยู่ใน folder(package) นั้นจะใช้ได้แค่ภายใน package นั้นเท่านั้น