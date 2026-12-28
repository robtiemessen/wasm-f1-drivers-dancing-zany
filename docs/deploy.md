# Publishing

Every push to `main` that changes the app is tested, built and published to
[f1-drivers-dancing.pages.dev](https://f1-drivers-dancing.pages.dev) by
[`deploy.yml`](../.github/workflows/deploy.yml). The first run creates the Cloudflare Pages
project. You can also start it by hand under **Actions → Deploy → Run workflow**.

## Secrets

The workflow needs two secrets, under **Settings → Secrets and variables → Actions**:

| Secret | Value |
|---|---|
| `CLOUDFLARE_API_TOKEN` | A token with only the **Cloudflare Pages: Edit** permission |
| `CLOUDFLARE_ACCOUNT_ID` | Your Cloudflare account ID |

Never commit them. Without them the workflow tests and builds, but doesn't publish.

## Your own domain

1. Register the domain, for example at Cloudflare.
2. In Cloudflare, open the Pages project, then **Custom domains → Set up a domain**.
3. Change the two addresses in `web/index.html`, used for link previews.

## In a fork

Change `PROJECT` in `deploy.yml` and the addresses in `web/index.html`.

## Another host

Any static host works: run `./build.sh` and upload `web/`. `web/_headers` holds the security
headers in Cloudflare's format; other hosts need them set in their own way.
