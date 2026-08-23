package service
import ("context"; "testing"; "task161-emergencycast/internal/model")
func TestTask161Bug07ReceiptRetryIdempotent(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Drill.Validate(ctx,d.ID); app.Drill.Launch(ctx,d.ID); first,err:=app.Receipt.Write(ctx,d.ID,1,model.ReceiptAck,"","one"); if err!=nil {t.Fatal(err)}; second,err:=app.Receipt.Write(ctx,d.ID,1,model.ReceiptAck,"","two"); if err!=nil {t.Fatal(err)}; if first.ID!=second.ID {t.Fatalf("ids %d %d",first.ID,second.ID)} }
