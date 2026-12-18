The CRD's schema is enforced by the API server, just like for built-in kinds.

1. Create Note `urgent` in `lesson-ext` with text `call back` and priority `9`. It fails: write the error to `{{.dir}}/error`.
2. Create it with priority `5` instead, and `pinned` set to `true`.
