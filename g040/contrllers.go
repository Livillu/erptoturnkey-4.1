package g040

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	"fmt"
	//"erptoturnkey-4.1/turnkey"
	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	"io"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
)

//整批上傳===============================================================
//"TI003=開立日期 TI019=確認碼 TI014=發票編號 TI013='2'企業用戶
//
func D0401S(date string) string {
	errmsg := ""
	var invoiceSearch = common.InvoiceSearch{}
	invoiceSearch.Tdate = date
	invoiceSearch.Tstuts = "Y"
	invoiceSearch.Tb2w = "1"
	results := common.AllowanceLists(invoiceSearch)
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		/*var c = turnkey.TurnkeyMessage{}
		parmat := turnkey.SrarchMessage{"C0401", invoiceid, "", "", "C", "O"}
		isExit := c.View(parmat)
		if isExit == nil || isExit.InvoiceNumber == "" {
			errmsg += "發票:" + tmp + "尚未上傳完成...\n"
		} else {*/
		errmsg += D0401(tmp)
		//}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}

func D0401(allowanceNumber string) string {
	Mig := "D0401"
	fsname := Mig + "-" + allowanceNumber + ".xml"
	var allowance = Allowance{}
	hj, errmsg := allowance.View(allowanceNumber)
	if string(hj.Main.AllowanceNumber) != "" && errmsg == "" {
		hj.Head1 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		hj.Head = "http://www.w3.org/2001/XMLSchema-instance"
		hj.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"

		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(hj); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		migpath := common.Uppack(Mig)
		if migpath != "" {
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
		} else {
			errmsg += "路徑不存在!!!!!"
		}
	}
	return errmsg
}

func PdfB0401(c *gin.Context) {
	allowanceNumber := "P241-20190726002" //c.PostForm("allowanceNumber")
	var allowance = Allowance{}
	hj, errmsg := allowance.View(allowanceNumber)
	if string(hj.Main.AllowanceNumber) != "" && errmsg == "" {
		namepath := PdfDoc(*hj)
		fmt.Println(namepath)
		if namepath != "" {
			c.Writer.Header().Add("Content-Type", "application/octet-stream")
			c.Writer.Header().Add("Content-Disposition", "attachment; filename= "+namepath)
			f, _ := os.Open(namepath)
			io.Copy(c.Writer, f)
		}
	}
}

func PdfDoc(allowance Allowance) string {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "", "/GenSenMaruGothicTW-Regular.ttf")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "B", "/GenSenMaruGothicTW-Bold.ttf")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "I", "/GenSenMaruGothicTW-Light.ttf")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "BI", "/GenSenMaruGothicTW-ExtraLight.ttf")
	pdf.AddPage()
	pdf.Image("./1234.jpg", 10, 10, 180, 0, false, "", 0, "")
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	x := 41.0
	y := 18.0
	pdf.Text(x, y, allowance.Main.Seller.Name)
	y += 7.0
	pdf.Text(x, y, allowance.Main.Seller.Identifier.String())
	y += 7.0
	pdf.Text(x, y, allowance.Main.Seller.Address)
	s, _ := strconv.Atoi(allowance.Main.AllowanceDate.String()[:4])
	date := strconv.Itoa(s - 1911)
	pdf.Text(x+74.0, y, "中華民國 "+date+" 年 "+allowance.Main.AllowanceDate.String()[4:6]+" 月 "+allowance.Main.AllowanceDate.String()[6:]+" 日")
	w := []float64{9.0, 8.0, 7.0, 6.0, 7.0, 14.0, 35.0, 12.0, 12.0, 25.0, 15.0, 8.0, 8.0, 8.0}
	y += 25.2
	pdf.SetFont("GenSenMaruGothicTW", "", 8)
	pdf.SetY(y)
	colh := 8.0
	for _, item := range allowance.Details.ProductItem {
		s, _ = strconv.Atoi(item.OriginalInvoiceDate.String()[:4])
		date = strconv.Itoa(s - 1911)
		pdf.CellFormat(w[0], colh, "三", "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[1], colh, date, "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[2], colh, item.OriginalInvoiceDate.String()[4:6], "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[3], colh, item.OriginalInvoiceDate.String()[6:], "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[4], colh, item.OriginalInvoiceNumber.String()[:2], "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[5], colh, item.OriginalInvoiceNumber.String()[2:], "0", 0, "L", false, 0, "")
		//pdf.CellFormat(w[6], colh, item.OriginalDescription, "0", 0, "L", false, 0, "")
		pdf.CellFormat(w[6], colh, "12.000*54455*09765", "0", 0, "L", false, 0, "")
		pdf.CellFormat(w[7], colh, strconv.FormatFloat(item.Quantity, 'f', -1, 64), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[8], colh, strconv.FormatFloat(item.UnitPrice, 'f', -1, 64), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[9], colh, strconv.FormatFloat(item.Amount, 'f', -1, 64), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[10], colh, strconv.FormatFloat(item.Tax, 'f', -1, 64), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[11], colh, "V", "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[12], colh, "", "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[13], colh, "", "0", 0, "C", false, 0, "")
		pdf.Ln(-1)
	}
	y += 31.4
	pdf.SetY(y)
	L1 := 0.0
	for i := 0; i < 9; i++ {
		L1 += w[i]
	}
	pdf.CellFormat(L1, colh, "", "0", 0, "R", false, 0, "")
	pdf.CellFormat(w[9], colh, strconv.FormatFloat(allowance.Amount.TotalAmount, 'f', -1, 64), "0", 0, "R", false, 0, "")
	pdf.CellFormat(w[10], colh, strconv.FormatFloat(allowance.Amount.TaxAmount, 'f', -1, 64), "0", 0, "R", false, 0, "")
	pdf.CellFormat(w[11]+w[12]+w[13], colh, "", "0", 0, "R", false, 0, "")
	pdf.SetFont("GenSenMaruGothicTW", "", 7)
	pdf.Text(37.6, 107.5, allowance.Main.Buyer.Name)
	pdf.Text(33.0, 114.4, allowance.Main.Buyer.Identifier.String())
	pdf.Text(33.0, 123.0, allowance.Main.Buyer.Address)
	fileStr := "./B0401" + "-" + allowance.Main.AllowanceNumber.String() + ".pdf"
	pdf.OutputFileAndClose(fileStr)
	return fileStr
}
