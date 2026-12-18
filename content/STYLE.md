# Writing questions

Every `question.md` follows the same shape, so it's always clear what already
exists and what you have to do.

1. **Context first, as plain sentences.** Say what already exists or what's
   wrong: "Deployment `api` in Namespace `wu-api` runs one replica."
2. **Every step starts with what to do.** Use a verb: Create, Add, Write, Fix,
   Find, Delete, Install, Upgrade, Scale, Roll back, Configure. A lead-in such
   as "In Namespace `x`," may come before the verb. `cka lint` checks this for
   numbered steps.
3. **Numbers are separate steps.** Use them only when there is more than one
   thing to do. A single action is a plain sentence.
4. **Bullets only list the details of one thing,** after a lead-in that ends
   in "with:", "that:" or "Give it:". Bullets are lower case, with no full stop.
5. **Name the kind, then the name:** "Create Pod `app`", not "Create a Pod
   named app".
6. **Answers go to files with "Write … to `file`."**, always "to".
7. **Constraints get their own line:** "Don't change the Deployment."
8. **The finish condition goes last, on a `**Done when:**` line,** when it's
   something you can check: "**Done when:** `cka-w2` is `Ready`."

Example:

```markdown
In Namespace `{{.ns}}`:

1. Create ConfigMap `app-config` with `APP_MODE=production`.
2. Create Pod `app` (image `{{.IMG_BUSYBOX}}`) that:
   - gets every key of `app-config` as an environment variable
   - mounts `app-config` read-only at `/etc/app`

**Done when:** `kubectl -n {{.ns}} exec app -- env` shows `APP_MODE`.
```
