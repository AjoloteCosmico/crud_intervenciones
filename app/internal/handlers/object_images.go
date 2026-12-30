package handlers

import (
 "bytes"
 "crypto/rand"
 "database/sql"
 "encoding/hex"
 "errors"
  "image"
  "image/jpeg"
 "image/png"
 "io"
  "net/http"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 "golang.org/x/image/webp"
 xdraw "golang.org/x/image/draw"
 "github.com/AjoloteCosmico/crud_intervenciones/app/internal/auth"
)

type imageConfig struct { dir string; maxWidth,maxHeight int; maxBytes,maxUpload int64 }
type decodedImage struct { img image.Image; format string; mime string; width,height int }
type imageResult struct {
 ID int64 `json:"id_imagen"`
 Width int `json:"ancho_px"`
 Height int `json:"alto_px"`
 Bytes int `json:"bytes"`
 MIME string `json:"mime_type"`
 Processed bool `json:"processed"`
 Message string `json:"message"`
}
func imageLimits() imageConfig {
 return imageConfig{
  dir: envImage("IMAGE_UPLOAD_DIR","/data/uploads"),
  maxWidth: envImageInt("IMAGE_MAX_WIDTH",1920), maxHeight: envImageInt("IMAGE_MAX_HEIGHT",1920),
  maxBytes: envImageInt64("IMAGE_MAX_BYTES",15728640), maxUpload: envImageInt64("IMAGE_MAX_UPLOAD_BYTES",52428800),
 }
}
func envImage(k,d string) string { if v:=strings.TrimSpace(os.Getenv(k)); v!="" { return v }; return d }
func envImageInt(k string,d int) int { n,e:=strconv.Atoi(os.Getenv(k)); if e!=nil||n<1||n>20000{return d}; return n }
func envImageInt64(k string,d int64) int64 { n,e:=strconv.ParseInt(os.Getenv(k),10,64); if e!=nil||n<1{return d}; return n }

func RegisterObjectImages(mux *http.ServeMux, db *sql.DB) {
 mux.HandleFunc("POST /api/v1/objetos/{id}/imagen",func(w http.ResponseWriter,r *http.Request){
  if !requireEditor(w,r){return}; session,_:=auth.CurrentSession(r); uploadObjectImage(w,r,db,session.UserID)
 })
 mux.HandleFunc("GET /api/v1/objetos/{id}/imagen",func(w http.ResponseWriter,r *http.Request){ serveObjectImage(w,r,db) })
 mux.Handle("GET /api/v1/admin/imagenes/auditoria",auth.RequireRoles(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ listImageAudit(w,r,db) }),"administrador"))
}

func uploadObjectImage(w http.ResponseWriter,r *http.Request,db *sql.DB,userID int64) {
 cfg:=imageLimits()
 id,err:=strconv.ParseInt(r.PathValue("id"),10,32); if err!=nil||id<1 {writeError(w,400,"invalid_object_id","Identificador de objeto inválido");return}
 if cfg.maxWidth<1||cfg.maxHeight<1||cfg.maxBytes<1||cfg.maxUpload<cfg.maxBytes {writeError(w,500,"image_config_invalid","La configuración de imágenes no es válida");return}
 r.Body=http.MaxBytesReader(w,r.Body,cfg.maxUpload+(2<<20))
 if err:=r.ParseMultipartForm(cfg.maxUpload); err!=nil {writeError(w,413,"image_upload_too_large","El archivo supera el límite de carga permitido");return}
 if r.MultipartForm!=nil {defer r.MultipartForm.RemoveAll()}
 file,header,err:=r.FormFile("imagen"); if err!=nil {writeError(w,400,"image_required","Selecciona una imagen");return}; defer file.Close()
 raw,err:=io.ReadAll(io.LimitReader(file,cfg.maxUpload+1)); if err!=nil||int64(len(raw))>cfg.maxUpload {writeError(w,413,"image_upload_too_large","El archivo supera el límite de carga permitido");return}
 decoded,err:=decodeSafeImage(raw,header.Filename); if err!=nil {writeError(w,415,"image_invalid",err.Error());return}
 var exists bool; if err:=db.QueryRowContext(r.Context(),"SELECT EXISTS(SELECT 1 FROM objeto WHERE id_objeto=$1 AND deleted_at IS NULL)",id).Scan(&exists); err!=nil {writeError(w,500,"database_error","No fue posible validar el objeto");return}; if !exists {writeError(w,404,"object_not_found","El objeto no existe");return}
 needs:=decoded.width>cfg.maxWidth||decoded.height>cfg.maxHeight||int64(len(raw))>cfg.maxBytes
 confirmed:=strings.EqualFold(r.FormValue("confirmar_reduccion"),"true")
 if needs&&!confirmed {
  _,_=db.ExecContext(r.Context(),`INSERT INTO auditoria_imagen(id_objeto,usuario_id,accion,resultado,formato_origen,ancho_origen,alto_origen,bytes_origen,detalle) VALUES($1,$2,'validacion','requiere_confirmacion',$3,$4,$5,$6,'Se solicitó autorización para reducir; no se almacenó el original')`,id,userID,decoded.format,decoded.width,decoded.height,len(raw))
  writeJSON(w,http.StatusConflict,map[string]any{"error":map[string]string{"code":"image_confirmation_required","message":"La imagen excede la resolución o el peso permitido."},"requires_confirmation":true,"original":map[string]any{"width":decoded.width,"height":decoded.height,"bytes":len(raw),"format":decoded.format},"limits":map[string]any{"width":cfg.maxWidth,"height":cfg.maxHeight,"bytes":cfg.maxBytes}})
  return
 }
 output:=raw; outMime:=decoded.mime; outFormat:=decoded.format; outWidth,outHeight:=decoded.width,decoded.height
 if needs {
  output,outMime,outFormat,outWidth,outHeight,err=processImage(decoded,cfg)
  if err!=nil {writeError(w,422,"image_processing_failed",err.Error());return}
 }
 if err:=persistObjectImage(r,db,cfg,id,userID,decoded,len(raw),output,outMime,outFormat,outWidth,outHeight,needs); err!=nil {writeError(w,500,"image_storage_failed","No fue posible guardar la imagen");return}
 result:=imageResult{Width:outWidth,Height:outHeight,Bytes:len(output),MIME:outMime,Processed:needs}
 if needs {result.Message="La imagen fue procesada y se guardó únicamente la versión reducida."} else {result.Message="La imagen se guardó sin modificaciones."}
 writeJSON(w,http.StatusCreated,map[string]any{"data":result})
}

func decodeSafeImage(raw []byte,filename string)(decodedImage,error){
 if len(raw)==0{return decodedImage{},errors.New("El archivo está vacío")}
 detected:=http.DetectContentType(raw)
 if len(raw)>=12 && string(raw[:4])=="RIFF" && string(raw[8:12])=="WEBP" { detected="image/webp" }
 var img image.Image; var format string; var err error
 switch detected {
 case "image/jpeg": img,format,err=image.Decode(bytes.NewReader(raw))
 case "image/png": img,format,err=image.Decode(bytes.NewReader(raw))
 case "image/webp": img,format,err=webp.Decode(bytes.NewReader(raw)); format="webp"
 default: return decodedImage{},errors.New("Formato no permitido. Usa JPEG, PNG o WebP.")
 }
 if err!=nil||img==nil{return decodedImage{},errors.New("La imagen está dañada o no se puede decodificar")}
 bounds:=img.Bounds(); width,height:=bounds.Dx(),bounds.Dy()
 if width<1||height<1||width>30000||height>30000||int64(width)*int64(height)>150000000{return decodedImage{},errors.New("Las dimensiones de la imagen son inválidas o exceden el límite de seguridad")}
 ext:=strings.ToLower(filepath.Ext(filename))
 expected:=map[string]string{".jpg":"jpeg",".jpeg":"jpeg",".png":"png",".webp":"webp"}
 if e,ok:=expected[ext]; ok&&e!=format{return decodedImage{},errors.New("La extensión del archivo no coincide con su contenido")}
 mimes:=map[string]string{"jpeg":"image/jpeg","png":"image/png","webp":"image/webp"}
 return decodedImage{img:img,format:format,mime:mimes[format],width:width,height:height},nil
}
func hasTransparency(img image.Image) bool {
 b:=img.Bounds()
 for y:=b.Min.Y;y<b.Max.Y;y++ { for x:=b.Min.X;x<b.Max.X;x++ { _,_,_,a:=img.At(x,y).RGBA(); if a<65535{return true} } }
 return false
}
func processImage(src decodedImage,cfg imageConfig)([]byte,string,string,int,int,error){
 ratio:=1.0
 if float64(cfg.maxWidth)/float64(src.width)<ratio {ratio=float64(cfg.maxWidth)/float64(src.width)}
 if float64(cfg.maxHeight)/float64(src.height)<ratio {ratio=float64(cfg.maxHeight)/float64(src.height)}
 width:=int(float64(src.width)*ratio); height:=int(float64(src.height)*ratio)
 if width<1{width=1};if height<1{height=1}
 alpha:=hasTransparency(src.img)
 for attempts:=0;attempts<24;attempts++ {
  scaled:=resizeNearest(src.img,width,height)
  var buf bytes.Buffer; var err error; format,mimeType:="jpeg","image/jpeg"
  if alpha {format,mimeType="png","image/png";err=png.Encode(&buf,scaled)} else {err=jpeg.Encode(&buf,scaled,&jpeg.Options{Quality:88})}
  if err!=nil{return nil,"","",0,0,err}
  if int64(buf.Len())<=cfg.maxBytes {return buf.Bytes(),mimeType,format,width,height,nil}
  if width==1&&height==1{break}
  width=width*9/10;height=height*9/10;if width<1{width=1};if height<1{height=1}
 }
 return nil,"","",0,0,errors.New("No fue posible reducir la imagen por debajo del peso máximo sin exceder los límites")
}
func resizeNearest(src image.Image,w,h int)*image.NRGBA{
 dst:=image.NewNRGBA(image.Rect(0,0,w,h))
 xdraw.CatmullRom.Scale(dst,dst.Bounds(),src,src.Bounds(),xdraw.Over,nil)
 return dst
}
func persistObjectImage(r *http.Request,db *sql.DB,cfg imageConfig,id,userID int64,src decodedImage,originalBytes int,data []byte,mimeType,format string,width,height int,processed bool)error{
 if err:=os.MkdirAll(filepath.Join(cfg.dir,"objects",strconv.FormatInt(id,10)),0750);err!=nil{return err}
 var token [16]byte;if _,err:=rand.Read(token[:]);err!=nil{return err}
 name:=hex.EncodeToString(token[:])+"."+format
 relative:=filepath.ToSlash(filepath.Join("objects",strconv.FormatInt(id,10),name))
 final:=filepath.Join(cfg.dir,filepath.FromSlash(relative))
 temp,err:=os.CreateTemp(filepath.Dir(final),".upload-*");if err!=nil{return err}
 tempName:=temp.Name();defer os.Remove(tempName)
 if _,err=temp.Write(data);err!=nil{temp.Close();return err};if err=temp.Sync();err!=nil{temp.Close();return err};if err=temp.Close();err!=nil{return err}
 tx,err:=db.BeginTx(r.Context(),nil);if err!=nil{return err};defer tx.Rollback()
 if _,err:=tx.ExecContext(r.Context(),"SELECT pg_advisory_xact_lock($1)",id);err!=nil{return err}
 var oldPath sql.NullString
 oldErr:=tx.QueryRowContext(r.Context(),"SELECT ruta_relativa FROM objeto_imagen WHERE id_objeto=$1 FOR UPDATE",id).Scan(&oldPath)
 if oldErr!=nil && !errors.Is(oldErr,sql.ErrNoRows) { return oldErr }
 if err=os.Rename(tempName,final);err!=nil{return err}
 _,err=tx.ExecContext(r.Context(),`INSERT INTO objeto_imagen(id_objeto,ruta_relativa,mime_type,ancho_px,alto_px,bytes,formato_origen,formato_guardado,subido_por,actualizado_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
 ON CONFLICT(id_objeto) DO UPDATE SET ruta_relativa=EXCLUDED.ruta_relativa,mime_type=EXCLUDED.mime_type,ancho_px=EXCLUDED.ancho_px,alto_px=EXCLUDED.alto_px,bytes=EXCLUDED.bytes,formato_origen=EXCLUDED.formato_origen,formato_guardado=EXCLUDED.formato_guardado,subido_por=EXCLUDED.subido_por,actualizado_at=NOW()`,id,relative,mimeType,width,height,len(data),src.format,format,userID)
 if err!=nil{os.Remove(final);return err}
 action,result:="upload","guardada_sin_cambios";if processed{action,result="reduccion","procesada"}
 _,err=tx.ExecContext(r.Context(),`INSERT INTO auditoria_imagen(id_objeto,usuario_id,accion,resultado,formato_origen,ancho_origen,alto_origen,bytes_origen,ancho_guardado,alto_guardado,bytes_guardados,detalle)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,id,userID,action,result,src.format,src.width,src.height,originalBytes,width,height,len(data),map[bool]string{true:"El original excedido no se almacenó; solo se guardó la salida procesada.",false:"Archivo validado y guardado sin transformación."}[processed])
 if err!=nil{os.Remove(final);return err}
 if err=tx.Commit();err!=nil{os.Remove(final);return err}
 if oldPath.Valid&&oldPath.String!=relative {old:=filepath.Join(cfg.dir,filepath.FromSlash(oldPath.String));_ = os.Remove(old)}
 return nil
}
func serveObjectImage(w http.ResponseWriter,r *http.Request,db *sql.DB){
 id,err:=strconv.ParseInt(r.PathValue("id"),10,32);if err!=nil||id<1{writeError(w,400,"invalid_object_id","Identificador inválido");return}
 var path,mimeType string
 err=db.QueryRowContext(r.Context(),"SELECT oi.ruta_relativa,oi.mime_type FROM objeto_imagen oi JOIN objeto o ON o.id_objeto=oi.id_objeto WHERE oi.id_objeto=$1 AND o.deleted_at IS NULL",id).Scan(&path,&mimeType)
 if errors.Is(err,sql.ErrNoRows){writeError(w,404,"image_not_found","El objeto no tiene imagen");return};if err!=nil{writeError(w,500,"database_error","No fue posible consultar la imagen");return}
 cfg:=imageLimits();clean:=filepath.Clean(filepath.FromSlash(path));if filepath.IsAbs(clean)||strings.HasPrefix(clean,".."){writeError(w,500,"image_path_invalid","Ruta de imagen inválida");return}
 f,err:=os.Open(filepath.Join(cfg.dir,clean));if err!=nil{writeError(w,404,"image_not_found","La imagen no está disponible");return};defer f.Close()
 w.Header().Set("Content-Type",mimeType);w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","private, no-store");w.Header().Set("Content-Disposition","inline")
 _,_=io.Copy(w,f)
}
func listImageAudit(w http.ResponseWriter,r *http.Request,db *sql.DB){
 limit:=50;if n,e:=strconv.Atoi(r.URL.Query().Get("limit"));e==nil&&n>0{limit=n};if limit>200{limit=200}
 var objectID any
 if s:=r.URL.Query().Get("objeto_id");s!=""{n,e:=strconv.ParseInt(s,10,32);if e!=nil||n<1{writeError(w,400,"invalid_object_id","Identificador inválido");return};objectID=n}
 rows,err:=db.QueryContext(r.Context(),`SELECT a.id_auditoria,a.id_objeto,a.usuario_id,u.nombre,a.fecha,a.accion,a.resultado,a.formato_origen,a.ancho_origen,a.alto_origen,a.bytes_origen,a.ancho_guardado,a.alto_guardado,a.bytes_guardados,a.detalle
 FROM auditoria_imagen a JOIN usuario u ON u.id_usuario=a.usuario_id WHERE ($1::integer IS NULL OR a.id_objeto=$1) ORDER BY a.fecha DESC LIMIT $2`,objectID,limit)
 if err!=nil{writeError(w,500,"database_error","No fue posible consultar auditoría");return};defer rows.Close()
 type audit struct{ID int64 `json:"id"`;ObjectID int64 `json:"id_objeto"`;UserID int64 `json:"usuario_id"`;User string `json:"usuario"`;Date time.Time `json:"fecha"`;Action string `json:"accion"`; Result string `json:"resultado"`; Format string `json:"formato_origen"`; Width int `json:"ancho_origen"`; Height int `json:"alto_origen"`; Bytes int64 `json:"bytes_origen"`; FinalWidth sql.NullInt64 `json:"ancho_guardado"`; FinalHeight sql.NullInt64 `json:"alto_guardado"`; FinalBytes sql.NullInt64 `json:"bytes_guardados"`; Detail sql.NullString `json:"detalle"`}
 out:=[]audit{}
 for rows.Next(){var a audit;if err:=rows.Scan(&a.ID,&a.ObjectID,&a.UserID,&a.User,&a.Date,&a.Action,&a.Result,&a.Format,&a.Width,&a.Height,&a.Bytes,&a.FinalWidth,&a.FinalHeight,&a.FinalBytes,&a.Detail);err!=nil{writeError(w,500,"database_error","No fue posible leer auditoría");return};out=append(out,a)}
 if err:=rows.Err();err!=nil{writeError(w,500,"database_error","No fue posible completar auditoría");return};writeJSON(w,200,map[string]any{"data":out})
}
