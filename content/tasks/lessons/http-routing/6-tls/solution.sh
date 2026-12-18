k -n lesson-http patch gateway web-gw --type=json -p '[{"op":"add","path":"/spec/listeners/-","value":
  {"name":"https","port":443,"protocol":"HTTPS","hostname":"app.cka.local",
   "tls":{"mode":"Terminate","certificateRefs":[{"kind":"Secret","name":"web-tls"}]}}}]'
