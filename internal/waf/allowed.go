package waf

// What requests may use. The Core Rule Set allows less by default, and would block ordinary APIs.
// Each entry stands between bars: since 4.32 the rules find nothing in a list without them.
const (
	methods      = "|GET| |HEAD| |POST| |OPTIONS| |PUT| |PATCH| |DELETE|"
	contentTypes = "|application/x-www-form-urlencoded| |multipart/form-data| |text/xml| |application/xml| |application/soap+xml| " +
		"|application/json| |application/x-ndjson| |application/merge-patch+json| |application/json-patch+json| |application/ld+json| " +
		"|application/octet-stream| |application/grpc| |application/grpc+proto| |application/grpc-web| |application/grpc-web+proto| " +
		"|application/x-protobuf| |application/protobuf| |text/plain| |application/pdf| |application/zip| |application/gzip| |application/x-gzip| " +
		"|application/x-tar| |image/png| |image/jpeg| |image/gif| |image/webp| |image/avif| |image/heic| |image/svg+xml| " +
		"|audio/mpeg| |audio/ogg| |audio/webm| |video/mp4| |video/webm| |video/quicktime| |application/vnd.docker.image.rootfs.diff.tar.gzip| " +
		"|application/vnd.docker.distribution.manifest.v2+json| |application/vnd.docker.distribution.manifest.list.v2+json| " +
		"|application/vnd.oci.image.manifest.v1+json| |application/vnd.oci.image.index.v1+json|"
)
