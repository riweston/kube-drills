- Like the ConfigMap volume, but `secret: {secretName: db-creds}`. Note it's `secretName`, not `name`.
- `defaultMode` sets the file mode. In YAML write it as octal with a leading zero: `defaultMode: 0400`.
  In JSON it has to be decimal: `256`.
- Files in a Secret or ConfigMap volume are symlinks, hence `ls -lL`.
