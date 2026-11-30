# Object Storage

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| OBJ-01 | **File upload.** Bus images go to object storage through a presigned upload. | A | P0 | Upload shows progress. The image attaches to the bus only after the upload completes. | AUTH-06 |
| OBJ-02 | **File access.** Bus images are viewable on public pages; ticket PDFs are served through short-lived links. | U, A | P0 | A ticket PDF link stops working after it expires. Private files are never reachable through a permanent URL. | OBJ-01 |
| OBJ-03 | **Upload validation.** Type and size limits. | A | P0 | Only JPEG, PNG and WebP up to 5 MB are accepted. Others are rejected before and after upload. | OBJ-01 |
| OBJ-04 | **Upload failure handling.** | A | P0 | A failed or abandoned upload leaves no broken image on the bus. The form keeps its data and offers retry. | OBJ-01 |
| OBJ-05 | **Unused file cleanup.** Remove files when an image is replaced or deleted. | System | P2 | Removed images are no longer retrievable. | OBJ-01 |

Ticket PDF storage is covered by TKT-05 in 12-e-ticket.md.
