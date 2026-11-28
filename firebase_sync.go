package main

import (
"context"
"log"

"cloud.google.com/go/firestore"
"google.golang.org/api/iterator"
"google.golang.org/api/option"
)

func (gw *Gateway) StartFirebaseSync(credPath string) {
ctx := context.Background()
opt := option.WithCredentialsFile(credPath)

client, err := firestore.NewClientWithDatabase(ctx, "fluxgate-f6a34", "default", opt)
if err != nil {
log.Fatalf("Firestore init error: %v", err)
}

go func() {
iter := client.Collection("api_keys").Snapshots(ctx)
for {
snap, err := iter.Next()
if err != nil {
log.Printf("[FIREBASE] api_keys listener error: %v", err)
continue
}

updatedKeys := make(map[string]bool)
for {
doc, err := snap.Documents.Next()
if err == iterator.Done {
break
}
if err != nil {
log.Printf("[FIREBASE] doc read error: %v", err)
break
}
data := doc.Data()
active, _ := data["active"].(bool)
keyVal, ok := data["key"].(string)
if !ok || keyVal == "" {
keyVal = doc.Ref.ID
}
if active {
updatedKeys[keyVal] = true
}
}

gw.mu.Lock()
gw.apiKeys = updatedKeys
gw.mu.Unlock()
log.Printf("[FIREBASE SYNC] Loaded %d active API key(s)", len(updatedKeys))
}
}()

go func() {
iter := client.Collection("gateway_config").Doc("default").Snapshots(ctx)
for {
snap, err := iter.Next()
if err != nil {
log.Printf("[FIREBASE] config listener error: %v", err)
continue
}
if !snap.Exists() {
continue
}

if rawLimit, ok := snap.Data()["rateLimitPerMin"]; ok {
var newLimit int
switch v := rawLimit.(type) {
case int64:
newLimit = int(v)
case float64:
newLimit = int(v)
}
if newLimit > 0 {
gw.mu.Lock()
gw.rateLimit = newLimit
gw.mu.Unlock()
log.Printf("[FIREBASE SYNC] Updated global rate limit to %d req/min", newLimit)
}
}
}
}()
}
