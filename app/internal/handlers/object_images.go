package handlers

import (
 "bytes"
 "crypto/rand"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "image"
 "image/color"
 "image/draw"
 "image/jpeg"
 "image/png"
 "io"
 "mime"
 "net/http"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 "golang.org/x/image/webp"
 "github.com/AjoloteCosmico/crud_intervenciones/app/internal/auth"
)

type imageSettings struct { dir string; maxWidth,maxHeight int; maxBytes,maxUpload int64 }
func imageConfig() imageSettings {
 return imageSettings{dir: envImage("IMAGE_UPLOAD_DIR","/data/uploads"), maxWidth: envInt("IMAGE_MAX_WIDTH",1920), maxHeight: envInt("IMAGE_MAX_HEIGHT",1920), maxBytes: envInt64("IMAGE_MAX_BYTES",15*1024*1024), maxUpload: envInt64("IMAGE_MAX_UPLOAD_BYTES",50*1024*1024)}
}
func envImage(k,d string) string { if v:=strings.TrimSpace(os.Getenv(k)); v!="" { return v }; return d }
func envInt(k string,d int) int { n,e:=strconv.Atoi(os.Getenv(k)); if e!=nil||n<1{return d}; return n }
func envInt64(k string,d int64) int64 { n,e:=strconv.ParseInt(os.Getenv(k),10,64); if e!=nil||n<1{return d}; return n }

type decodedImage struct { img image.Image; format string; width,height int }
func decodeUploaded(data []byte) (decodedImage,error) {
 cfg,format,err:=image.DecodeConfig(bytes.NewReader(data)); if err!=nil{return decodedImage{},err}
 if cfg.Width<1||cfg.Height<1||cfg.Width>12000||cfg.Height>12000||int64(cfg.Width)*int64(cfg.Height)>80000000 { return decodedImage{},fmt.Errorf("dimensiones excesivas o inválidas") }
 var img image.Image
 switch format {
 case "jpeg","png": img,format,err=image.Decode(bytes.NewReader(data))
 case "webp": img,err=webp.Decode(bytes.NewReader(data))
 default: return decodedImage{},fmt.Errorf("formato no admitido")
 }
 if err!=nil{return decodedImage{},err}
 if format=="jpg" {format="jpeg"}
 return decodedImage{img:img,format:format,width:cfg.Width,height:cfg.Height},nil
}
func hasAlpha(img image.Image) bool {
 b:=img.Bounds()
 for y:=b.Min.Y;y<b.Max.Y;y++ { for x:=b.Min.X;x<b.Max.X;x++ { _,_,_,a:=img.At(x,y).RGBA(); if a!=0xffff{return true} } }
 return false
}
func resizeImage(src image.Image,w,h int) image.Image {
 dst:=image.NewRGBA(image.Rect(0,0,w,h))
 draw.CatmullRom.Scale(dst,dst.Bounds(),src,src.Bounds(),draw.Over,nil)
 return dst
}
func encodeProcessed(src image.Image, maxW,maxH int, maxBytes int64) ([]byte,string,int,int,error) {
 bounds:=src.Bounds(); w,h:=bounds.Dx(),bounds.Dy()
 scale:=1.0
 if w>maxW { if s:=float64(maxW)/float64(w);s<scale{scale=s} }
 if h>maxH { if s:=float64(maxH)/float64(h);s<scale{scale=s} }
 alpha:=hasAlpha(src)
 for attempts:=0;attempts<24;attempts++ {
  nw,nh:=int(float64(w)*scale),int(float64(h)*scale); if nw<1{nw=1};if nh<1{nh=1}
  current:=src
  if nw!=w||nh!=h {current=resizeImage(src,nw,nh)}
  var buf bytes.Buffer
  var format string
  var err error
  if alpha { err=png.Encode(&buf,current);format="png" } else { err=jpeg.Encode(&buf,current,&jpeg.Options{Quality:88});format="jpeg" }
  if err!=nil{return nil,"",0,0,err}
  if int64(buf.Len())<=maxBytes {return buf.Bytes(),format,nw,nh,nil}
  // If size alone is excessive, progressively reduce dimensions. Never upscale.
  scale*=0.82
 }
 return nil,"",0,0,fmt.Errorf("no se pudo alcanzar el peso máximo sin exceder los límites")
}
func randomImageName() (string,error) { var b [16]byte; if _,e:=rand.Read(b[:]);e!=nil{return "",e};return hex.EncodeToString(b[:]),nil }

func RegisterObjectImages(mux *http.ServeMux,db *sql.DB) {
 mux.HandleFunc("POST /api/v1/objetos/{id}/imagen",func(w http.ResponseWriter,r *http.Request){
  if !requireEditor(w,r){return}; s,_:=auth.CurrentSession(r); uploadObjectImage(w,r,db,s.UserID)
 })
 mux.HandleFunc("GET /api/v1/objetos/{id}/imagen",func(w http.ResponseWriter,r *http.Request){ serveObjectImage(w,r,db) })
 mux.Handle("GET /api/v1/admin/imagenes/auditoria",auth.RequireRoles(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ listImageAudit(w,r,db) }),"administrador"))
}

func uploadObjectImage(w http.ResponseWriter,r *http.Request,db *sql.DB,userID int64) {
 settings:=imageConfig()
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{writeError(w,400,"invalid_object_id","Identificador de objeto inválido");return}
 r.Body=http.MaxBytesReader(w,r.Body,settings.maxUpload+1024*1024)
 if err:=r.ParseMultipartForm(settings.maxUpload);err!=nil{writeError(w,413,"upload_too_large","El archivo supera el límite de carga permitido");return}
 if r.MultipartForm!=nil{defer r.MultipartForm.RemoveAll()}
 file,_,err:=r.FormFile("imagen");if err!=nil{writeError(w,400,"missing_image","Selecciona una imagen");return};defer file.Close()
 data,err:=io.ReadAll(io.LimitReader(file,settings.maxUpload+1));if err!=nil||int64(len(data))>settings.maxUpload{writeError(w,413,"upload_too_large","El archivo supera el límite de carga permitido");return}
 decoded,err:=decodeUploaded(data);if err!=nil{writeError(w,415,"invalid_image","El archivo no es una imagen JPEG, PNG o WebP válida");return}
 over:=decoded.width>settings.maxWidth||decoded.height>settings.maxHeight||int64(len(data))>settings.maxBytes
 confirm:=r.FormValue("confirmar_reduccion")=="true"
 if over&&!confirm {
  if err:=recordImageAudit(r,db,id,userID,decoded,len(data),"validacion","requiere_confirmacion",nil,nil,0,"El archivo excede los límites; no se almacenó");err!=nil{writeError(w,500,"audit_failed","No fue posible registrar el intento");return}
  writeJSON(w,http.StatusConflict,map[string]any{"error":map[string]string{"code":"image_requires_confirmation","message":"La imagen excede la resolución o el peso permitido."},"requires_confirmation":true,"original":map[string]any{"format":decoded.format,"width":decoded.width,"height":decoded.height,"bytes":len(data)},"limits":map[string]any{"width":settings.maxWidth,"height":settings.maxHeight,"bytes":settings.maxBytes}})
  return
 }
 finalData:=data; finalFormat:=decoded.format; finalW,finalH:=decoded.width,decoded.height; processed:=false
 if over {
  finalData,finalFormat,finalW,finalH,err=encodeProcessed(decoded.img,settings.maxWidth,settings.maxHeight,settings.maxBytes)
  if err!=nil{_ = recordImageAudit(r,db,id,userID,decoded,len(data),"reduccion","fallido",nil,nil,0,err.Error());writeError(w,422,"image_processing_failed","No fue posible reducir la imagen dentro de los límites configurados");return}
  processed=true
 }
 if int64(len(finalData))>settings.maxBytes||finalW>settings.maxWidth||finalH>settings.maxHeight{writeError(w,422,"image_limits_not_met","La imagen procesada no cumple los límites");return}
 if _,err:=db.ExecContext(r.Context(),"SELECT 1 FROM objeto WHERE id_objeto=$1 AND deleted_at IS NULL",id);err!=nil{if errors.Is(err,sql.ErrNoRows){writeError(w,404,"object_not_found","El objeto no existe")}else{writeError(w,500,"database_error","No fue posible validar el objeto")};return}
 name,err:=randomImageName();if err!=nil{writeError(w,500,"storage_error","No fue posible preparar el archivo");return}
 ext:=".jpg";mimeType:="image/jpeg";if finalFormat=="png"{ext=".png";mimeType="image/png"}else if finalFormat=="webp"{ext=".webp";mimeType="image/webp"}
 rel:=filepath.ToSlash(filepath.Join("object-images",name+ext)); root:=settings.dir
 if err:=os.MkdirAll(filepath.Join(root,"object-images"),0750);err!=nil{writeError(w,500,"storage_error","No fue posible preparar el almacenamiento");return}
 temp,err:=os.CreateTemp(filepath.Join(root,"object-images"),".upload-*");if err!=nil{writeError(w,500,"storage_error","No fue posible crear el archivo");return}
 tempName:=temp.Name();defer os.Remove(tempName)
 if _,err=temp.Write(finalData);err!=nil{temp.Close();writeError(w,500,"storage_error","No fue posible escribir la imagen");return}
 if err=temp.Sync();err!=nil{temp.Close();writeError(w,500,"storage_error","No fue posible sincronizar la imagen");return};if err=temp.Close();err!=nil{writeError(w,500,"storage_error","No fue posible cerrar la imagen");return}
 finalPath:=filepath.Join(root,filepath.FromSlash(rel))
 tx,err:=db.BeginTx(r.Context(),nil);if err!=nil{writeError(w,500,"database_error","No fue posible iniciar la operación");return};defer tx.Rollback()
 var oldPath sql.NullString
 _=tx.QueryRowContext(r.Context(),"SELECT ruta_relativa FROM objeto_imagen WHERE id_objeto=$1 FOR UPDATE",id).Scan(&oldPath)
 if err=os.Rename(tempName,finalPath);err!=nil{writeError(w,500,"storage_error","No fue posible guardar la imagen");return}
 _,err=tx.ExecContext(r.Context(),`INSERT INTO objeto_imagen(id_objeto,ruta_relativa,mime_type,ancho_px,alto_px,bytes,formato_origen,formato_guardado,subido_por,actualizado_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
 ON CONFLICT(id_objeto) DO UPDATE SET ruta_relativa=EXCLUDED.ruta_relativa,mime_type=EXCLUDED.mime_type,ancho_px=EXCLUDED.ancho_px,alto_px=EXCLUDED.alto_px,bytes=EXCLUDED.bytes,formato_origen=EXCLUDED.formato_origen,formato_guardado=EXCLUDED.formato_guardado,subido_por=EXCLUDED.subido_por,actualizado_at=NOW()`,id,rel,mimeType,finalW,finalH,len(finalData),decoded.format,finalFormat,userID)
 if err==nil {action:="guardada_sin_cambios";if processed{action="reducida"};result:="correcto";_,err=tx.ExecContext(r.Context(),`INSERT INTO auditoria_imagen(id_objeto,usuario_id,accion,resultado,formato_origen,ancho_origen,alto_origen,bytes_origen,ancho_guardado,alto_guardado,bytes_guardados,detalle) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,id,userID,action,result,decoded.format,decoded.width,decoded.height,len(data),finalW,finalH,len(finalData),map[bool]string{true:"Usuario autorizó la reducción; original descartado",false:"Imagen validada y guardada sin transformación"}[processed])}
 if err!=nil{_ = os.Remove(finalPath);writeError(w,500,"database_error","No fue posible registrar la imagen");return}
 if err=tx.Commit();err!=nil{_ = os.Remove(finalPath);writeError(w,500,"database_error","No fue posible confirmar la imagen");return}
 if oldPath.Valid&&oldPath.String!=rel{old:=filepath.Join(root,filepath.Clean(filepath.FromSlash(oldPath.String)));_ = os.Remove(old)}
 writeJSON(w,http.StatusCreated,map[string]any{"data":map[string]any{"object_id":id,"width":finalW,"height":finalH,"bytes":len(finalData),"mime_type":mimeType,"processed":processed,"message":map[bool]string{true:"Imagen procesada y guardada; el archivo original no se conservó.",false:"Imagen guardada sin modificaciones."}[processed]}})
}
func recordImageAudit(r *http.Request,db *sql.DB,id,userID int64,d decodedImage,size int,action,result string,fw,fh *int,fb int64,detail string) error {
 _,err:=db.ExecContext(r.Context(),`INSERT INTO auditoria_imagen(id_objeto,usuario_id,accion,resultado,formato_origen,ancho_origen,alto_origen,bytes_origen,ancho_guardado,alto_guardado,bytes_guardados,detalle) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,id,userID,action,result,d.format,d.width,d.height,size,fw,fh,fb,detail);return err
}
func serveObjectImage(w http.ResponseWriter,r *http.Request,db *sql.DB) {
 id,err:=strconv.ParseInt(r.PathValue("id"),10,64);if err!=nil||id<1{writeError(w,400,"invalid_object_id","Identificador inválido");return}
 var rel,mimeType string;var size int64
 err=db.QueryRowContext(r.Context(),"SELECT oi.ruta_relativa,oi.mime_type,oi.bytes FROM objeto_imagen oi JOIN objeto o ON o.id_objeto=oi.id_objeto WHERE oi.id_objeto=$1 AND o.deleted_at IS NULL",id).Scan(&rel,&mimeType,&size)
 if errors.Is(err,sql.ErrNoRows){writeError(w,404,"image_not_found","El objeto no tiene imagen");return};if err!=nil{writeError(w,500,"database_error","No fue posible consultar la imagen");return}
 root:=filepath.Clean(imageConfig().dir);path:=filepath.Join(root,filepath.Clean(filepath.FromSlash(rel)))
 if !strings.HasPrefix(path,root+string(os.PathSeparator)){writeError(w,500,"storage_error","Ruta de imagen inválida");return}
 f,err:=os.Open(path);if err!=nil{writeError(w,404,"image_file_missing","El archivo de imagen no está disponible");return};defer f.Close()
 w.Header().Set("Content-Type",mimeType);w.Header().Set("Content-Length",strconv.FormatInt(size,10));w.Header().Set("Content-Disposition","inline");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Cache-Control","private, no-store")
 _,_=io.Copy(w,f)
}
func listImageAudit(w http.ResponseWriter,r *http.Request,db *sql.DB) {
 limit:=50;if v:=r.URL.Query().Get("limit");v!=""{n,e:=strconv.Atoi(v);if e!=nil||n<1||n>200{writeError(w,400,"invalid_limit","El límite debe estar entre 1 y 200");return};limit=n}
 query:=`SELECT a.id_auditoria,a.id_objeto,a.usuario_id,u.nombre,a.fecha,a.accion,a.resultado,a.formato_origen,a.ancho_origen,a.alto_origen,a.bytes_origen,a.ancho_guardado,a.alto_guardado,a.bytes_guardados,a.detalle FROM auditoria_imagen a JOIN usuario u ON u.id_usuario=a.usuario_id`
 args:=[]any{};if v:=r.URL.Query().Get("objeto_id");v!=""{id,e:=strconv.ParseInt(v,10,64);if e!=nil||id<1{writeError(w,400,"invalid_object_id","Identificador inválido");return};query+=" WHERE a.id_objeto=$1";args=append(args,id)}
 query+=" ORDER BY a.fecha DESC LIMIT $"+strconv.Itoa(len(args)+1);args=append(args,limit)
 rows,err:=db.QueryContext(r.Context(),query,args...);if err!=nil{writeError(w,500,"database_error","No fue posible consultar auditoría");return};defer rows.Close()
 type entry struct{ID int64 `json:"id"`;ObjectID int64 `json:"object_id"`;UserID int64 `json:"user_id"`;User string `json:"user"`;Date time.Time `json:"date"`;Action,Result,Format string;Width,Height int;Bytes int64;FinalWidth,FinalHeight sql.NullInt64;FinalBytes sql.NullInt64;Detail sql.NullString}
 out:=make([]map[string]any,0)
 for rows.Next(){var e entry;if err:=rows.Scan(&e.ID,&e.ObjectID,&e.UserID,&e.User,&e.Date,&e.Action,&e.Result,&e.Format,&e.Width,&e.Height,&e.Bytes,&e.FinalWidth,&e.FinalHeight,&e.FinalBytes,&e.Detail);err!=nil{writeError(w,500,"database_error","No fue posible leer auditoría");return};out=append(out,map[string]any{"id":e.ID,"object_id":e.ObjectID,"user_id":e.UserID,"user":e.User,"date":e.Date,"action":e.Action,"result":e.Result,"format":e.Format,"width":e.Width,"height":e.Height,"bytes":e.Bytes,"final_width":nullableInt(e.FinalWidth),"final_height":nullableInt(e.FinalHeight),"final_bytes":nullableInt(e.FinalBytes),"detail":e.Detail.String})}
 if err:=rows.Err();err!=nil{writeError(w,500,"database_error","No fue posible completar auditoría");return}
 writeJSON(w,200,map[string]any{"data":out})
}
func nullableInt(v sql.NullInt64) any {if !v.Valid{return nil};return v.Int64}
var _ = color.RGBA{}
var _ = mime.TypeByExtension
var _ = json.Valid
