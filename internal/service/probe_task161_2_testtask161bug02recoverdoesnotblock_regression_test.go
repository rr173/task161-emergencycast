package service
import ("context"; "testing"; "time")
func TestTask161Bug02RecoverDoesNotBlock(t *testing.T) { app,_:=newTestApp(t); seedStandardDataset(t,app); ctx,cancel:=context.WithTimeout(context.Background(),200*time.Millisecond); defer cancel(); counts,err:=app.Recover(ctx); if err!=nil { t.Fatalf("recover: %v",err) }; if counts["regions"]!=2 { t.Fatalf("counts=%v",counts) } }
