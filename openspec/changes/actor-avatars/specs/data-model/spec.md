## ADDED Requirements

### Requirement: An actor carries at most one picture

An actor SHALL carry at most one uploaded picture, owned by its tenant. The actor SHALL carry the
picture's digest as `avatar_image`, empty when it has none. A person in several tenants SHALL
carry a separate picture in each. The system actor SHALL carry none.

#### Scenario: A person sets a picture in one tenant

- **WHEN** a person who belongs to tenants A and B sets a picture while signed in to A
- **THEN** their actor in A carries `avatar_image` and their actor in B carries none

### Requirement: A picture is re-encoded to a fixed square

An accepted upload SHALL be decoded, cropped to its centre square, scaled to 128 by 128 pixels
and stored re-encoded as PNG. Only the re-encoded bytes SHALL be stored, so no metadata of the
upload is kept. A JPEG's EXIF orientation SHALL be applied before it is dropped.

#### Scenario: A JPEG photo with EXIF is stored without it

- **WHEN** a 300 by 200 JPEG carrying EXIF with a GPS position is uploaded
- **THEN** the stored picture is a 128 by 128 PNG and its bytes carry no EXIF and no position

#### Scenario: A rotated phone photo is stored upright

- **WHEN** a JPEG whose EXIF orientation says rotate 90 degrees is uploaded
- **THEN** the stored picture is the image turned upright

### Requirement: Only small PNG, JPEG and WebP images are accepted

An upload SHALL be refused unless its bytes are a PNG, JPEG or WebP image of at most 1 MiB whose
declared width and height are each at most 4096 pixels. The declared dimensions SHALL be read
from the header and refused before the image is decoded.

#### Scenario: A file over the byte limit

- **WHEN** an upload of 1 MiB and one byte is sent
- **THEN** it is refused as invalid naming the 1 MiB limit and the picture is unchanged

#### Scenario: A huge declared canvas

- **WHEN** a small PNG whose header declares 20000 by 20000 pixels is uploaded
- **THEN** it is refused as invalid naming the 4096 pixel limit, without decoding the image

#### Scenario: Not an image

- **WHEN** an HTML document, an SVG or a GIF is uploaded
- **THEN** it is refused as invalid saying only PNG, JPEG and WebP are accepted

### Requirement: An upload's name and type must agree with its bytes

When an upload names a file, its extension SHALL be `.png`, `.jpg`, `.jpeg` or `.webp` and SHALL
name the format its bytes are. A declared content type other than `application/octet-stream`
SHALL agree with the bytes too. Either disagreement SHALL be refused.

#### Scenario: A PNG named as a JPEG

- **WHEN** a PNG is uploaded with the name `photo.jpg`
- **THEN** it is refused as invalid saying the file is a PNG image named as JPEG

### Requirement: Data after the image is refused

An upload SHALL be refused when bytes follow the image's end: after the PNG `IEND` chunk, after
the JPEG end-of-image marker that closes its scans, or past the length its WebP RIFF header
declares.

#### Scenario: A PNG with an archive appended

- **WHEN** a valid PNG followed by a ZIP archive is uploaded
- **THEN** it is refused as invalid saying the file carries data after the image
