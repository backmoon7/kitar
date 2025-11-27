package generate_api

import (
"context"
"encoding/base64"
"fmt"
"github.com/aws/aws-sdk-go-v2/aws"
"github.com/aws/aws-sdk-go-v2/config"
"github.com/aws/aws-sdk-go-v2/service/s3"
"github.com/gin-gonic/gin"
"github.com/go-pdf/fpdf"
"github.com/sirupsen/logrus"
"imgindex/common/res"
"imgindex/global"
"os"
"path/filepath"
"strings"
)

type GenerateApi struct{}

type GenerateApiRequest struct {
Nama           string `json:"nama"`
NomorKontak    string `json:"nomorKontak"`
NomorReferensi string `json:"nomorReferensi"`
MerekHP        string `json:"merekHP"`
Kapasitas      string `json:"kapasitas"`
Warna          string `json:"warna"`
NomorIMEI      string `json:"nomorIMEI"`
Pembayaran     string `json:"pembayaran"`
Tanggal        string `json:"tanggal"`
Konsinyor      string `json:"konsinyor"`
Konsinyi       string `json:"konsinyi"`
Sign64         string `json:"sign64"`
}

func DrawSeparator(pdf *fpdf.Fpdf) {
y := pdf.GetY()
pdf.SetDrawColor(180, 180, 180)
pdf.Line(10, y+3, 200, y+3)
pdf.Ln(6)
}

type CheckIfSignedRequest struct {
	NomorReferensi string `form:"nomorReferensi" binding:"required"`
}

func getS3Client() (*s3.Client, error) {
	fg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(global.Config.AWS.Region))
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(cfg), nil
}

func (GenerateApi) CheckIfSigned(c *gin.Context) {
	var cr CheckIfSignedRequest
	if err := c.ShouldBindQuery(&cr); err != nil {
		logrus.Error(err)
		res.FailWithError(err, c)
		return
	}

	if global.Config.AWS.BucketName != "" {
		client, err := getS3Client()
		if err == nil {
			key := cr.NomorReferensi + ".pdf"
			_, err := client.HeadObject(context.TODO(), &s3.HeadObjectInput{
				Bucket: aws.String(global.Config.AWS.BucketName),
				Key:    aws.String(key),
			})
			if err == nil {
				res.OkWithData(true, c)
				return
			}
		}
	}

	res.OkWithData(global.Cache.ReadCache(cr.NomorReferensi), c)
}

func (GenerateApi) GeneratePDFView(c *gin.Context) {
var cr GenerateApiRequest
err := c.ShouldBindJSON(&cr)
if err != nil {
res.FailWithError(err, c)
return
}

dirPath := "./pdf"
if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
dirPath = "/tmp"
}

if _, err = os.Stat(dirPath); err != nil {
if os.IsNotExist(err) {
err = os.MkdirAll(dirPath, os.ModePerm)
if err != nil {
res.FailWithMsg("无法创建pdf目录: "+err.Error(), c)
return
}
} else {
res.FailWithError(err, c)
return
}
}
savePath := filepath.Join(dirPath, cr.NomorReferensi+".pdf")
pdf := fpdf.New("P", "mm", "A4", "")
pdf.AddPage()
pdf.SetFont("Arial", "B", 16)
logoPath := "./assets/kitar.jpg"
logoH := 20.0
logoW := 20.0
pageW, _ := pdf.GetPageSize()
pdf.ImageOptions(logoPath, (pageW-logoW)/2, 10, logoW, logoH, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
pdf.SetY(10.0 + logoH)
pdf.Cell(190, 10, "Perjanjian Konsinyasi")
pdf.Ln(12)
pdf.SetFont("Arial", "", 12)
pdf.Cell(190, 8, "Perjanjian Konsinyasi (Perjanjian) ini dibuat antara:")
pdf.Ln(8)
DrawSeparator(pdf)
pdf.Cell(190, 8, "1. Konsinyor")
pdf.Ln(8)
pdf.Cell(190, 8, "Nama: "+cr.Nama)
pdf.Ln(8)
pdf.Cell(190, 8, "Nomor Kontak (HP): "+cr.NomorKontak)
pdf.Ln(8)
DrawSeparator(pdf)
pdf.Cell(190, 8, "2. Nomor Referensi Konsinyasi: "+cr.NomorReferensi)
pdf.Ln(8)
DrawSeparator(pdf)
pdf.Cell(190, 8, "3. Barang & Pembayaran kepada Konsinyor:")
pdf.Ln(8)
pdf.Cell(190, 8, "Konsinyi setuju untuk membayar Konsinyor untuk unit yang terjual dengan rincian berikut:")
pdf.Ln(8)
pdf.Cell(190, 8, "- Merek HP: "+cr.MerekHP)
pdf.Ln(8)
pdf.Cell(190, 8, "- Kapasitas (dalam GB): "+cr.Kapasitas)
pdf.Ln(8)
pdf.Cell(190, 8, "- Warna: "+cr.Warna)
pdf.Ln(8)
pdf.Cell(190, 8, "- Nomor IMEI: "+cr.NomorIMEI)
pdf.Ln(8)
DrawSeparator(pdf)
pdf.MultiCell(190, 8, "4. Pembayaran kepada Konsinyor: Konsinyi setuju untuk membayar kepada Konsinyor sejumlah:Rp"+cr.Pembayaran, "", "", false)
DrawSeparator(pdf)
pdf.MultiCell(190, 8, "5. Kewajiban Pajak: Konsinyor dengan ini menyatakan dan menyetujui bahwa seluruh kewajiban pajak pribadi yang timbul dari Perjanjian ini merupakan tanggung jawab penuh Konsinyor, dan Konsinyi tidak menanggung tanggung jawab apapun terkait hal tersebut.", "", "", false)
pdf.Cell(190, 8, "Ditetapkan pada tanggal: "+cr.Tanggal)
pdf.Ln(8)
pdf.Cell(190, 8, "Konsinyor: "+cr.Konsinyor)
pdf.Ln(8)
pdf.Cell(190, 8, "Konsinyi: "+cr.Konsinyi)
pdf.Ln(8)
DrawSeparator(pdf)
pdf.Cell(190, 8, "6. Pernyataan Konsinyor:")
pdf.Ln(8)
pdf.MultiCell(190, 8, "Dengan ini saya menyatakan bahwa:\n Saya adalah pemilik sah yang berhak atas barang yang dikonsinyasikan.\n Barang tersebut bukan hasil tindak pidana, bukan barang curian, dan bebas dari sengketa hukum.\n Saya bertanggung jawab sepenuhnya apabila pernyataan ini terbukti tidak benar di kemudian hari.", "", "", false)
DrawSeparator(pdf)
if cr.Sign64 != "" {
b64data := cr.Sign64
idx := strings.Index(b64data, "base64,")
if idx >= 0 {
b64data = b64data[idx+7:]
}
imgBytes, err := base64.StdEncoding.DecodeString(b64data)
if err != nil {
res.FailWithMsg(fmt.Sprintf("解码失败,%s", err), c)
return
}
tmpDir := "./pdf"
if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
tmpDir = "/tmp"
}
tmp := filepath.Join(tmpDir, "signature.png")
err = os.WriteFile(tmp, imgBytes, 0644)
if err != nil {
res.FailWithMsg(fmt.Sprintf("保存图片,%s", err), c)
return
}
pdf.Ln(8)
pdf.Cell(60, 8, "Signature:")
pdf.ImageOptions(tmp, 75, pdf.GetY(), 50, 0, false, fpdf.ImageOptions{ImageType: "PNG", ReadDpi: true}, 0, "")
os.Remove(tmp)
}
err = pdf.OutputFileAndClose(savePath)
if err != nil {
logrus.Errorf("存pdf文件出现错误:%s", err.Error())
res.FailWithError(err, c)
}
if global.Config.AWS.BucketName != "" {
file, err := os.Open(savePath)
if err == nil {
defer file.Close()
client, err := getS3Client()
if err == nil {
_, err = client.PutObject(context.TODO(), &s3.PutObjectInput{
Bucket: aws.String(global.Config.AWS.BucketName),
Key:    aws.String(cr.NomorReferensi + ".pdf"),
Body:   file,
})
if err != nil {
logrus.Errorf("S3上传失败: %s", err.Error())
}
}
}
}
err = global.Cache.WriteCache(cr.NomorReferensi)
if err != nil {
logrus.Errorf("存缓存出现错误:%s", err.Error())
if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
res.FailWithError(err, c)
return
}
}
res.OkWithMsg("success", c)
}
