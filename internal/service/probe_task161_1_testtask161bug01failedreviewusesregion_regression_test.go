package service
import ("context"; "reflect"; "testing"; "task161-emergencycast/internal/model")
func TestTask161Bug01FailedReviewUsesRegion(t *testing.T) { app,_:=newTestApp(t); ctx:=context.Background(); d:=seedStandardDataset(t,app); app.Drill.Validate(ctx,d.ID); app.Drill.Launch(ctx,d.ID); app.Receipt.Write(ctx,d.ID,1,model.ReceiptNack,"NACK","failed"); app.Drill.Complete(ctx,d.ID); r,err:=app.Review.Build(ctx,d.ID); if err!=nil { t.Fatal(err) }; if !reflect.DeepEqual(r.FailedRegions,[]string{"T-CITY"}) { t.Fatalf("failed regions=%v",r.FailedRegions) } }
