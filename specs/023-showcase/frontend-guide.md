# Frontend integration guide — showcase

These showcase routes do not change any Product, Cart, Order, or Payment response.

| Method | Path | Access | Data |
|---|---|---|---|
| GET | `/api/v1/showcase` | Public | Published `{data:{document,version}}` |
| GET | `/api/v1/showcase/image?url=...` | Public | JPEG/PNG/WebP bytes for an uploaded Cloudinary image belonging to the configured cloud |
| GET | `/api/v1/admin/showcase` | ADMIN | Draft `{data:{document,version}}` |
| PUT | `/api/v1/admin/showcase` | ADMIN | Request `{document,version}`; returns new draft snapshot |
| POST | `/api/v1/admin/showcase/publish` | ADMIN | Request `{version}`; returns published snapshot |
| GET | `/api/v1/admin/showcase/images?page=1&pageSize=30&search=` | ADMIN | Reusable active image library page |
| POST | `/api/v1/admin/showcase/images` | ADMIN | Multipart `image`; returns the stored media asset with status 201 |
| DELETE | `/api/v1/admin/showcase/images/{imageID}` | ADMIN | Archives the library record; returns 204 |

`document.sections[]` contains `id`, `name`, `height`, and ordered `elements[]`.
Each element has localized `title` and `description`, an `effectId`, and normalized
`desktop`/`tablet` rectangles. Artwork elements may carry `detailCode`, category,
collection, material, dimensions, year, notes, and gallery URLs. An artwork may
also carry `backImageUrl` for a separately uploaded Flip reverse.
The detail gallery remains independent of this image. The client must
send the last draft version on every write and refresh on `409 CONFLICT`.

The document optionally contains `smoothScroll`. An element may use `float3d`,
`fan`, `deck`, `curved`, or `fold` in addition to the original effect IDs.
Multi-image element effects use ordered `effectSources` entries (`main`,
`gallery`, or `element`). A section may set `effectId` to `fan`, `deck`, or
`curved` and order its members with `effectElementIds`. Publishing requires two
resolvable images for an active multi-image effect; drafts may remain incomplete.
## Showcase image upload

New endpoint: `POST /api/v1/admin/showcase/images` (ADMIN). Send multipart field
`image` containing one JPEG, PNG, or WebP file up to 10 MB. On success (201),
the response is `data:{id,url,originalName,width,height,createdAt}`. Read
`data.url` and assign it to the element `imageUrl` or append it to
`gallery`; then save the draft with `PUT /api/v1/admin/showcase` and publish when
ready. Errors use the standard API envelope.

Every successful upload is inserted into the reusable library. List it with
`GET /api/v1/admin/showcase/images`; the response is
`data:{items,page,pageSize,total}` and accepts an optional filename `search`.
Migration `00024` also imports Cloudinary URLs already used by the draft or
published snapshot. `DELETE /api/v1/admin/showcase/images/{imageID}` archives
the record only: it never deletes the Cloudinary object and therefore cannot
break a draft or published page that still references the URL.

Use `/api/v1/showcase/image?url=${encodeURIComponent(imageUrl)}` when rendering
an uploaded Cloudinary image if the frontend optimizer cannot reach Cloudinary.
Invalid source URLs return 400; unavailable images return 502.
