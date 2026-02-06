package bases

import (
	"database/sql"
	"fmt"
	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/liuzl/gocc"
	"github.com/nfnt/resize"
	"image/jpeg"
	"image/png"
	"io"
	"io/ioutil"
	"log"
	"mime/multipart"
	"os"
	"strconv"
	"strings"
	"time"
)

const sqlconnection = "server=erp;user id=sa;password=1234_DS;database=effectwork;port=1433"

//下載檔案
func FieldDown(c *gin.Context, downloadName, destFile string) {
	//downloadName := "test"+time.Now().Format("20060102150405") + ".csv"

	header := c.Writer.Header()
	header["Content-type"] = []string{"application/octet-stream"}
	header["Content-Disposition"] = []string{"attachment; filename= " + downloadName}

	file, err := os.Open(destFile)
	if err != nil {
		c.String(200, "%v", err)
		return
	}
	defer file.Close()

	io.Copy(c.Writer, file)
}

//縮圖
func ThumderUpload(file *multipart.FileHeader, newwidth int, pathname string) {
	s := strings.LastIndex(file.Filename, ".")
	ex := ""
	if s > 0 {
		ex = file.Filename[s:]
	}
	src, err := file.Open()
	if err != nil {
		return
	}
	defer src.Close()
	fmt.Println("Fileex:", ex)
	if ex == ".png" {
		img, err := png.Decode(src)
		if err != nil {
			log.Fatal(err)
		}
		src.Close()
		r := img.Bounds()
		oriwidth := r.Dx()
		if newwidth > oriwidth {
			newwidth = oriwidth
		}
		m := resize.Resize(uint(newwidth), 0, img, resize.Lanczos3)
		out, err := os.Create(pathname)
		if err != nil {
			log.Fatal(err)
		}
		defer out.Close()
		// write new image to file
		png.Encode(out, m)
	}
	if ex == ".jpg" {
		img, err := jpeg.Decode(src)
		if err != nil {
			log.Fatal(err)
		}
		src.Close()

		m := resize.Resize(100, 0, img, resize.Lanczos3)
		out, err := os.Create(pathname)
		if err != nil {
			log.Fatal(err)
		}
		defer out.Close()
		jpeg.Encode(out, m, nil)
	}
}

/*檔案日期編碼 */
func FilenameToMumber(filename, index string) string {
	s := strings.LastIndex(filename, ".")
	ex := ""
	if s > 0 {
		ex = filename[s:]
	}
	t := time.Now()
	return fmt.Sprint(t.Unix()) + index + ex
}

//簡體轉繁體
func StoT(in string) string {
	s2tw, err := gocc.New("s2tw")
	if err != nil {
		log.Fatal(err)
	}
	out, err := s2tw.Convert(in)
	if err != nil {
		log.Fatal(err)
	}
	return out
}

//繁體轉簡體
func TtoS(in string) string {
	tw2s, err := gocc.New("tw2s")
	if err != nil {
		log.Fatal(err)
	}
	out, err := tw2s.Convert(in)
	if err != nil {
		log.Fatal(err)
	}
	return out
}

func Responsemsg(msg string, c *gin.Context) {
	c.Writer.Header().Add("Content-Type", "text/html; charset=utf-8")
	smsg := "<script>alert('" + msg + "');window.history.back();</script>"
	c.String(200, smsg)
}
func CheckErr(err error) string {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return msg
}

//登入判斷
func Isloged(c *gin.Context) (bool, string) {
	userinfo := ""
	islogin := false
	session := sessions.Default(c)
	v := session.Get("us_no")
	if v != nil {
		userinfo = v.(string)
		if len(userinfo) == 6 {
			islogin = true
		}
	}
	return islogin, userinfo
}

func Middchecklog() gin.HandlerFunc {
	return func(c *gin.Context) {
		isok := false
		isok, _ = Isloged(c)
		if isok {
			c.Next()
			return
		} else {
			c.Abort()
			return
		}
	}
}

//取得SESSION VALUE
func GetSessionVal(c *gin.Context, sname string) string {
	userinfo := ""
	session := sessions.Default(c)
	v := session.Get(sname)
	if v != nil {
		userinfo = v.(string)
	}
	return userinfo
}

/*自動產生表單SESSION驗證碼
return:SESSION驗證碼
*/
func FormVerify(c *gin.Context) string {
	session := sessions.Default(c)
	t := time.Now().Local()
	xxtoken := t.Format("20060102030405")
	session.Set("xxtoken", xxtoken)
	session.Save()
	return xxtoken
}

//取得表單驗證碼
func Cxxtoken(c *gin.Context, htmlDoc string) {
	xxtoken := FormVerify(c)
	fmt.Println("xxtoken:", xxtoken)
	m := make(map[string]string)
	m["xxtoken"] = xxtoken
	FileToHtmlContext(c, htmlDoc, m)
}

/*FORM 多檔上傳檔
serverdir:上傳SERVER目錄 "flies/effects/"
userpath:上傳個人目錄 "100285"
filesname:FORM 表單名稱
return:上傳檔清單
*/
func ReadUpdateFlies(serverdir, userpath, formname string, c *gin.Context) string {
	urlpath := ""
	form, err := c.MultipartForm()
	if err != nil {
		fmt.Println(err)
	} else {
		files := form.File[formname]
		serverdir += userpath
		for index, file := range files {
			if index == 0 {
				if _, err := os.Stat(serverdir); os.IsNotExist(err) {
					os.Mkdir(serverdir, os.ModeDir)
				}
			}
			newfilename := FilenameToMumber(file.Filename, strconv.Itoa(index))
			//fmt.Println("New Filename:", newfilename)
			//ThumderUpload(file, 100, "./"+newfilename)
			dst := serverdir + "/" + newfilename
			fmt.Println("New Filename path:", dst)
			c.SaveUploadedFile(file, dst)
			if urlpath != "" {
				urlpath += ","
			}
			urlpath += newfilename
		}
	}
	return urlpath
}

//員工清單
type Emopty struct {
	Us_no   string
	Us_name string
}

func Mgetemptys(sqlwhere string) *[]Emopty {
	var tmps []Emopty
	sqlstring := "SELECT Us_no,Us_name FROM us001 WHERE 1<>1"
	if sqlwhere != "" {
		sqlstring += " OR (" + sqlwhere + ")"
	}
	db, err := sql.Open("mssql", sqlconnection)
	if err != nil {
		//errmsg = "資料庫連線異常錯誤!!!!"
		CheckErr(err)
	}
	defer db.Close()
	rows, _ := db.Query(sqlstring)
	var Us_no, Us_name sql.NullString
	for rows.Next() {
		rows.Scan(&Us_no, &Us_name)
		tmp := Emopty{Us_no.String, Us_name.String}
		tmps = append(tmps, tmp)
	}

	return &tmps
}

//使用者資訊
type Userinfo struct {
	Us_id     string
	Us_no     string
	Us_name   string
	Us_email  string
	Us_depart string
	Us_mam    string
	Us_cp     string
	Us_upid   string
	Us_enable string
	Us_id2    string
}

/*
登入驗證
usno:帳號
uspwd:密碼
*/

func (c Userinfo) Mloginpost(usno, uspwd string) Userinfo {
	fmt.Println("取得使用者資訊:", usno)
	sqlstring := "SELECT Us_id,Us_no,Us_name,Us_email,Dp_01,Us_mam,Us_cp,Us_upid,Us_enable,super_mam FROM us001 WHERE Us_enable='1' AND Us_no=$1 AND Us_pwd=$2"
	//fmt.Println(sqlstring)
	db, err := sql.Open("mssql", sqlconnection)
	if err == nil {
		row := db.QueryRow(sqlstring, usno, uspwd)
		var us_id, us_no, us_name, us_email, dp_01, us_mam, us_cp, us_upid, us_enable, super_mam sql.NullString
		row.Scan(&us_id, &us_no, &us_name, &us_email, &dp_01, &us_mam, &us_cp, &us_upid, &us_enable, &super_mam)
		c = Userinfo{us_id.String, us_no.String, us_name.String, us_email.String, dp_01.String, us_mam.String, us_cp.String, us_upid.String, us_enable.String, super_mam.String}
	} else {
		fmt.Println(err)
	}
	return c
}

/*
取得使用者應用程式工具列
usno:帳號
mpindex:
*/

type Ap01 struct {
	Ap_id   string
	Ap_name string
	Ap_up   string
	Ap_url  string
	Ap_use  string
	Ap_tar  string
}

//APP 管理
func (c Ap01) Insert() string {
	msg := ""
	db, _ := sql.Open("mssql", sqlconnection)
	defer db.Close()
	querystring := "INSERT INTO ap01 (ap_name,ap_up,ap_url,ap_use,ap_tar) VALUES($1,$2,$3,$4,$5)"
	db.Exec(querystring, c.Ap_name, c.Ap_up, c.Ap_url, c.Ap_use, c.Ap_tar)
	return msg
}

func (c Ap01) Update() string {
	msg := ""
	db, _ := sql.Open("mssql", sqlconnection)
	defer db.Close()
	querystring := "Update ap01 SET ap_name=$2,ap_up=$3,ap_url=$4,ap_use=$5,ap_tar=$6 WHERE ap_id=$1"
	db.Exec(querystring, c.Ap_name, c.Ap_up, c.Ap_url, c.Ap_use, c.Ap_id, c.Ap_tar)
	return msg
}

func (c Ap01) Delete() string {
	msg := ""
	db, _ := sql.Open("mssql", sqlconnection)
	defer db.Close()
	querystring := "DELETE FROM ap01 WHERE ap_id=$1"
	db.Exec(querystring, c.Ap_id)
	return msg
}

//取得全部應用程式 id=0
func Mleftlist(id string) string {
	db, _ := sql.Open("mssql", sqlconnection)
	msg := ""
	rows, _ := db.Query("SELECT ap_id,ap_name,ap_up,ap_url,ap_use,ap_tar FROM ap01 WHERE ap_up=$1", id)
	for rows.Next() {
		var ap_id, ap_name, ap_up, ap_url, ap_use, ap_tar sql.NullString
		rows.Scan(&ap_id, &ap_name, &ap_up, &ap_url, &ap_use, &ap_tar)
		var Ap_id, Ap_name, Ap_url, Ap_use, Ap_tar, Uderlists string
		Ap_id = `"id":` + ap_id.String
		Ap_name = `,"text":"` + ap_name.String + `"`
		Ap_use = `,"use":` + ap_use.String

		if ap_url.String != "" {
			Ap_url = `,"url":"` + ap_url.String + `"`
			Ap_tar = `,"tar":` + ap_tar.String
		}
		Uderlists = Mleftlist(ap_id.String)
		if Uderlists != "" {
			Uderlists = `,"state":"closed","children":` + Uderlists
		}
		if msg != "" {
			msg += ","
		}
		msg += "{" + Ap_id + Ap_name + Ap_use + Ap_url + Ap_tar + Uderlists + "}"
	}
	if msg != "" {
		msg = "[" + msg + "]"
	}
	rows.Close()
	db.Close()
	return msg
}

//建立系統SESSIONS
//func CreateSession(c *gin.Context ,sname string){

//}

func FileToHtmlContext(c *gin.Context, filepath string, m map[string]string) {
	html := "Page 401 Not Find !!!!"
	url := c.Request.RequestURI
	//fmt.Println(url)
	counts := strings.LastIndex(url, "/")
	htext := url[:counts]
	//ttext := url[counts:]
	//fmt.Println("counts1:", counts)
	//fmt.Println("ftext1:", htext)
	//fmt.Println("btext1:", ttext)
	url = "." + htext + "/views/" + filepath
	//fmt.Println("fiels:", url)
	contect, err := ioutil.ReadFile(url)
	if err == nil {
		html = string(contect)
		if m != nil {
			for key, value := range m {
				html = Paramtreplace(html, key, value)
				fmt.Println(key, value)
			}
		}
	} else {
		CheckErr(err)
	}
	c.Header("Content-Type", "text/html")
	c.String(200, html)
}

func Paramtreplace(filetext, key, value string) string {
	old := "{{." + key + "}}"
	return strings.Replace(filetext, old, value, -1)
}

/*
//You can use a slice expression on a string to get the last three bytes.

s      := "12121211122"
first3 := s[0:3]
last3  := s[len(s)-3:]

//Or if you're using unicode you can do something like:

s      := []rune("世界世界世界")
first3 := string(s[0:3])
last3  := string(s[len(s)-3:])*/
