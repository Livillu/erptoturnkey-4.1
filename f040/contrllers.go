package f040

import (
	"bytes"
	"encoding/xml"
	"erptoturnkey-4.1/common"
	//"erptoturnkey-4.1/turnkey"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf"
	"github.com/tealeg/xlsx"
	"io"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
	"time"
)

//WEB區間查詢顯示===============================================================
func FA0401S(c *gin.Context) {
	type Tojson struct {
		Rows  []common.FMain `json:"rows"`
		Total int            `json:"total"`
	}
	ct := common.InvoSearch{}
	c.ShouldBind(&ct)
	if len(ct.InvoiceDate1) == 10 {
		TG021 := ct.InvoiceDate1[:4] + ct.InvoiceDate1[5:7] + ct.InvoiceDate1[8:10]
		ct.InvoiceDate1 = TG021
		if len(ct.InvoiceDate2) == 10 {
			TG022 := ct.InvoiceDate2[:4] + ct.InvoiceDate2[5:7] + ct.InvoiceDate2[8:10]
			ct.InvoiceDate2 = TG022
		}
		rows := common.InvoDisplay(ct)
		jsonmsg := Tojson{*rows, len(*rows)}
		c.JSON(200, jsonmsg)
	}
}

//電子發票轉檔上傳
func FA0401Send(c *gin.Context) {
	errmsg := ""
	results := c.PostForm("msg")
	aresults := strings.Split(results, ",")
	for _, tmp := range aresults {
		errmsg += F0401Erp(tmp)
	}
	if errmsg == "" {
		errmsg = "上傳成功...."
	}
	c.String(200, errmsg)
}

//Erp轉檔Xml
func F0401Erp(invoiceid string) string {
	var invoice = Invoice{}
	tmp, errmsg := invoice.View(invoiceid)
	if errmsg == "" {
		errmsg = F0401ToXmls(*tmp)
		//更新銷貨單狀態
		if errmsg == "" {
			ChangState(invoiceid, "G")
		}
	}
	return errmsg
}
func F0401ToXmls(invoice Invoice) string {
	Mig := "F0401"
	errmsg := ""
	if string(invoice.Main.InvoiceNumber) != "" {
		invoice.Head = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer
		invoice.Head1 = "http://www.w3.org/2001/XMLSchema-instance"	
		invoice.Head2 = "urn:GEINV:eInvoiceMessage:" + Mig + ":" + common.MigVer + " " + Mig + ".xsd"
		w := &bytes.Buffer{}
		w.Write(common.Msg)
		enc := xml.NewEncoder(w)
		enc.Indent("", "  ")
		if err := enc.Encode(invoice); err != nil {
			panic(err)
		}
		tmp, _ := ioutil.ReadAll(w)
		ioutil.WriteFile("F0401.xml", tmp, 0644)
		/*migpath := common.Uppack(Mig)
		if migpath != "" {
			fsname := Mig + "-" + string(invoice.Main.InvoiceNumber) + ".xml"
			ioutil.WriteFile(migpath+fsname, tmp, 0644)
			errmsg += turnkey.InvoiceInsert(Mig, string(invoice.Main.InvoiceNumber))
		} else {
			errmsg += "路徑不存在!!!!!"
		}*/
	}
	return errmsg
}

//發票轉PDF
func PdfF0401s(c *gin.Context) {
	var invoicetmps []Invoice
	invoiceid := c.Query("invoid")
	s := strings.Split(invoiceid, ",")
	for _, tp := range s {
		var invoicetmp = Invoice{}
		invoice, _ := invoicetmp.View(tp)
		invoicetmps = append(invoicetmps, *invoice)
	}
	namepath := PdfDocs(invoicetmps)
	if namepath != "" {
		c.Writer.Header().Add("Content-Type", "application/octet-stream")
		c.Writer.Header().Add("Content-Disposition", "attachment; filename= "+namepath)
		f, _ := os.Open(namepath)
		io.Copy(c.Writer, f)
		f.Close()
	}
}

func PdfDocs(invoices []Invoice) string {
	// Column widths
	fileStr := ""
	if len(invoices) > 0 {
		pdf := gofpdf.New("P", "mm", "A4", "")
		for index, invoice := range invoices {
			PdfDocTmp(invoice, pdf, index)
		}
		fileStr = "./A0401" + "-" + time.Now().Format("20060102") + ".pdf"
		pdf.OutputFileAndClose(fileStr)
	}
	return fileStr
}
func PdfDocTmp(invoice Invoice, pdf *gofpdf.Fpdf, index int) {
	tcount := index % 2
	if tcount == 1 {
		pdf.SetY(160)
	} else {
		pdf.AddPage()
	}
	header := []string{"產品品名", "數量", "單價", "金額", "備註"}
	pdf.AddUTF8Font("GenSenMaruGothicTW", "", "/GenSenMaruGothicTW-Regular.ttf")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "B", "/GenSenMaruGothicTW-Bold.ttf")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "I", "/GenSenMaruGothicTW-Light.ttf")
	pdf.AddUTF8Font("GenSenMaruGothicTW", "BI", "/GenSenMaruGothicTW-ExtraLight.ttf")
	pdf.SetFont("GenSenMaruGothicTW", "", 12)

	w := []float64{60.0, 25.0, 20.0, 25.0, 60.0}
	wSum := 0.0
	for _, v := range w {
		wSum += v
	}
	left := (210 - wSum) / 2
	// 	Header
	InvoiceDate := invoice.Main.InvoiceDate.String()
	InvoiceDate = InvoiceDate[0:4] + "-" + InvoiceDate[4:6] + "-" + InvoiceDate[6:8]
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	pdf.SetX(left)
	pdf.CellFormat(wSum, 10, "電子發票證明聯", "0", 0, "C", false, 0, "")
	pdf.SetX(left)
	pdf.SetY(pdf.GetY() + 5)
	pdf.CellFormat(wSum, 10, InvoiceDate, "0", 0, "C", false, 0, "")
	pdf.SetX(left)
	pdf.SetY(pdf.GetY() + 5)
	pdf.CellFormat(wSum, 10, "發票編號："+invoice.Main.InvoiceNumber.String(), "0", 0, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetY(pdf.GetY() + 5)
	pdf.CellFormat(wSum-50, 10, "買方："+invoice.Main.Buyer.Name, "0", 0, "L", false, 0, "")
	pdf.CellFormat(50, 10, "格   式：25", "0", 0, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetY(pdf.GetY() + 5)
	pdf.CellFormat(wSum, 10, "統一編號："+invoice.Main.Buyer.Identifier.String(), "0", 0, "L", false, 0, "")
	pdf.SetX(left)
	pdf.SetY(pdf.GetY() + 5)
	pdf.CellFormat(wSum, 10, "住址："+invoice.Main.Buyer.Address, "0", 0, "L", false, 0, "")
	pdf.Ln(-1)
	pdf.SetX(left)
	for j, str := range header {
		pdf.CellFormat(w[j], 6, str, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)
	heigh := pdf.GetY()
	pdf.SetX(left)
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	pdf.CellFormat(w[0], 40, "", "1", 0, "C", false, 0, "")
	pdf.CellFormat(w[1], 40, "", "1", 0, "R", false, 0, "")
	pdf.CellFormat(w[2], 40, "", "1", 0, "R", false, 0, "")
	pdf.CellFormat(w[3], 40, "", "1", 0, "R", false, 0, "")
	pdf.CellFormat(w[4], 40, "", "1", 0, "C", false, 0, "")
	pdf.Ln(-1)
	f1 := wSum - w[3] - w[4]
	pdf.SetX(left)
	w1 := 8.0
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	pdf.CellFormat(f1, w1, "銷售額合計", "1", 0, "L", false, 0, "")
	pdf.CellFormat(25, w1, common.StrDelimit(strconv.Itoa(int(invoice.Amount.SalesAmount)), ",", 3), "1", 0, "R", false, 0, "")
	pdf.CellFormat(60, w1, "營業人蓋統一發票專用章", "1", 0, "C", false, 0, "")
	pdf.Ln(-1)
	c1 := f1 / 7
	pdf.SetX(left)
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	tax1 := ""
	tax2 := ""
	tax3 := ""
	switch invoice.Amount.TaxType.String() {
	case "1":
		tax1 = "V"
	case "2":
		tax2 = "V"
	case "3":
		tax3 = "V"
	}
	pdf.CellFormat(c1, 8, "營業稅", "1", 0, "C", false, 0, "")
	pdf.CellFormat(c1, 8, "應稅", "1", 0, "C", false, 0, "")
	pdf.CellFormat(c1, 8, tax1, "1", 0, "C", false, 0, "")
	pdf.CellFormat(c1, 8, "零稅率", "1", 0, "C", false, 0, "")
	pdf.CellFormat(c1, 8, tax2, "1", 0, "L", false, 0, "")
	pdf.CellFormat(c1, 8, "免稅", "1", 0, "L", false, 0, "")
	pdf.CellFormat(c1, 8, tax3, "1", 0, "L", false, 0, "")
	pdf.CellFormat(25, w1, common.StrDelimit(strconv.Itoa(int(invoice.Amount.TaxAmount)), ",", 3), "1", 0, "R", false, 0, "")
	pdf.MultiCell(60, 24, "", "1", "LT", false)
	pdf.SetY(pdf.GetY() - 24)
	pdf.SetX(left + wSum - 60)
	pdf.Cell(60, 8, "賣方:"+invoice.Main.Seller.Name)
	pdf.SetY(pdf.GetY() + 8)
	pdf.SetX(left)
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	pdf.CellFormat(f1, 8, "總計", "1", 0, "L", false, 0, "")
	pdf.CellFormat(25, w1, common.StrDelimit(strconv.Itoa(int(invoice.Amount.TotalAmount)), ",", 3), "1", 0, "R", false, 0, "")
	pdf.Cell(60, 8, "統一編號:"+invoice.Main.Seller.Identifier.String())
	pdf.SetY(pdf.GetY() + 8)
	pdf.SetX(left)
	pdf.SetFont("GenSenMaruGothicTW", "", 10)
	pdf.CellFormat(f1+25, 8, "總計新台幣: "+common.ChMunber(strconv.FormatFloat(invoice.Amount.TotalAmount, 'f', 0, 64)), "1", 0, "L", false, 0, "")
	pdf.Cell(60, 8, "地址:"+invoice.Main.Seller.Address)
	pdf.SetY(heigh)
	for _, productItem := range invoice.Details.ProductItem {
		Remark := productItem.Remark
		if len([]rune(Remark)) > 18 {
			Remark = string([]rune(Remark)[:18])
		}
		pdf.SetX(left)
		pdf.SetFont("GenSenMaruGothicTW", "", 10)
		pdf.CellFormat(w[0], 5, productItem.Description, "0", 0, "C", false, 0, "")
		pdf.CellFormat(w[1], 5, common.StrDelimit(strconv.FormatFloat(productItem.Quantity, 'f', 2, 64), ",", 3), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[2], 5, strconv.FormatFloat(productItem.UnitPrice, 'g', 5, 64), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[3], 5, common.StrDelimit(strconv.FormatFloat(productItem.Amount, 'f', 0, 64), ",", 3), "0", 0, "R", false, 0, "")
		pdf.CellFormat(w[4], 5, Remark, "0", 0, "L", false, 0, "")
		pdf.Ln(-1)
	}
}

func F0401Print(invoiceid string) map[string]string {
	var m = make(map[string]string)
	var invoicetmp = Invoice{}
	invoice1, _ := invoicetmp.View(invoiceid)
	invoice := *invoice1
	m["invno"] = invoice.Main.InvoiceNumber.String()
	m["invdate"] = invoice.Main.InvoiceDate.String()
	m["buyname"] = invoice.Main.Buyer.Name
	m["buyid"] = invoice.Main.Buyer.Identifier.String()
	m["buyaddr"] = invoice.Main.Buyer.Address
	m["salename"] = invoice.Main.Seller.Name
	m["saleid"] = invoice.Main.Seller.Identifier.String()
	m["saleaddr"] = invoice.Main.Seller.Address
	m["SalesAmount"] = common.StrDelimit(strconv.FormatFloat(invoice.Amount.SalesAmount, 'f', 0, 64), ",", 3)
	m["TaxAmount"] = common.StrDelimit(strconv.FormatFloat(invoice.Amount.TaxAmount, 'f', 0, 64), ",", 3)
	m["TotalAmount"] = common.StrDelimit(strconv.FormatFloat(invoice.Amount.TotalAmount, 'f', 0, 64), ",", 3)
	m["CTaxAmount"] = common.ChMunber(strconv.FormatFloat(invoice.Amount.TotalAmount, 'f', 0, 64))
	tax1 := ""
	tax2 := ""
	tax3 := ""
	switch invoice.Amount.TaxType.String() {
	case "1":
		tax1 = "V"
	case "2":
		tax2 = "V"
	case "3":
		tax3 = "V"
	}
	m["Tax1"] = tax1
	m["Tax2"] = tax2
	m["Tax3"] = tax3
	datacontex := ""
	for _, productItem := range invoice.Details.ProductItem {
		html := "<tr>"
		html += "    <td>" + productItem.Description + "</td>"
		html += "    <td align='right'>" + common.StrDelimit(strconv.FormatFloat(productItem.Quantity, 'f', 2, 64), ",", 3) + "</td>"
		html += "    <td align='right'>" + strconv.FormatFloat(productItem.UnitPrice, 'g', 5, 64) + "</td>"
		html += "    <td align='right'>" + common.StrDelimit(strconv.FormatFloat(productItem.Amount, 'f', 0, 64), ",", 3) + "</td>"
		html += "    <td>" + productItem.Remark + "</td>"
		html += "</tr>"
		datacontex += html
	}
	m["datacontex"] = datacontex
	return m
}

//xlsx匯入
func F0401InvoiceXlsx(excelFileName string) string {
	errmsg := ""
	//excelFileName = "/home/tealeg/foo.xlsx"
	xlFile, err := xlsx.OpenFile(excelFileName)
	if err != nil {
		errmsg = "路徑不存在!!!!!"
	} else {
		var main Main
		var amount Amount
		var details Details
		sheet := xlFile.Sheets[0]
		sheet1 := xlFile.Sheets[1]
		for i, row := range sheet.Rows {
			if i > 0 {
				main.InvoiceNumber = common.InvoiceNumberType(row.Cells[0].String())
				main.InvoiceDate = common.DateType(row.Cells[1].String())
				main.InvoiceTime = common.TimeType(row.Cells[2].String())
				main.Seller.Identifier = common.BAN(row.Cells[3].String())
				main.Seller.Name = row.Cells[4].String()
				main.Seller.Address = row.Cells[5].String()
				main.Buyer.Identifier = common.BAN(row.Cells[6].String())
				main.Buyer.Name = row.Cells[7].String()
				main.CustomsClearanceMark = common.CustomsClearanceMarkEnum(row.Cells[8].String())
				main.InvoiceType = common.InvoiceTypeEnum(row.Cells[9].String())
				main.DonateMark = common.DonateMarkEnum(row.Cells[10].String())
				amount.SalesAmount, _ = row.Cells[11].Float()
				amount.TaxType = common.TaxTypeEnum(row.Cells[12].String())
				tmpval,_:=row.Cells[13].Float()
				amount.TaxRate = common.TaxRateEnum(tmpval)
				amount.TaxAmount, _ = row.Cells[14].Float()
				amount.TotalAmount, _ = row.Cells[15].Float()
				for index, row1 := range sheet1.Rows {
					if index > 0 && row1.Cells[0].String() == row1.Cells[0].String() {
						productItem := ProductItem{}
						productItem.Description = row1.Cells[1].String()
						productItem.Quantity, _ = row1.Cells[2].Float()
						productItem.UnitPrice, _ = row1.Cells[3].Float()
						productItem.Amount, _ = row1.Cells[4].Float()
						productItem.SequenceNumber = strconv.Itoa(index)
						details.ProductItem = append(details.ProductItem, productItem)
					}
				}
			}
		}
		invoice := Invoice{"", "", "", main, details, amount}
		errmsg += invoice.Main.Checked()
		errmsg += invoice.Details.Checked(string(invoice.Main.InvoiceNumber))
		errmsg += invoice.Amount.Checked()
		if errmsg == "" {
			errmsg = F0401ToXmls(invoice)
		}
	}
	if errmsg != "" {
		fmt.Println(errmsg)
	}
	return errmsg
}
