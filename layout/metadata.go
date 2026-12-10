package layout

func WithMetadata(data ...MetadataProps) HeadOptFunc {
	return func(p *HeadProps) {
		p.Metadata = data
	}
}
