Deployment `site` in Namespace `lesson-pods` runs one nginx container, `web`. In this lesson you'll add
containers that work alongside it.

Add an `emptyDir` volume `html` to `site`, mounted at `/usr/share/nginx/html` in `web`.

The volume starts empty and hides nginx's own page, so nginx answers `403 Forbidden` for now. The next
step fills it.
