interface Props {
  text: string
  className?: string
  inline?: boolean
}

function isBulletLine(line: string) {
  return /^-\s*\S/.test(line.trim())
}

function isNumberedLine(line: string) {
  return /^\d+[.)]\s+\S/.test(line.trim())
}

function imageUrl(line: string) {
  const match = line.trim().match(/^\[Image:\s*(.+?)\]$/)
  return match?.[1]
}

function cleanBullet(line: string) {
  return line.trim().replace(/^-\s*/, '')
}

function cleanNumbered(line: string) {
  return line.trim().replace(/^\d+[.)]\s+/, '')
}

export function FormattedText({ text, className = '', inline = false }: Props) {
  const blocks = text
    .split(/\n{2,}/)
    .map(block => block.trim())
    .filter(Boolean)

  if (inline && blocks.length === 1) {
    const lines = blocks[0].split('\n').map(line => line.trim()).filter(Boolean)
    if (!lines.some(line => isBulletLine(line) || isNumberedLine(line) || imageUrl(line))) {
      return <span className={className}>{lines.join(' ')}</span>
    }
  }

  return (
    <div className={className}>
      {blocks.map((block, blockIndex) => {
        const lines = block.split('\n').map(line => line.trim()).filter(Boolean)
        const allBullets = lines.length > 0 && lines.every(isBulletLine)
        const allNumbered = lines.length > 0 && lines.every(isNumberedLine)
        const image = lines.length === 1 ? imageUrl(lines[0]) : undefined

        if (allBullets) {
          return (
            <ul key={blockIndex} className={blockIndex > 0 ? 'mt-2 list-disc space-y-1 pl-5' : 'list-disc space-y-1 pl-5'}>
              {lines.map((line, lineIndex) => (
                <li key={lineIndex}>{cleanBullet(line)}</li>
              ))}
            </ul>
          )
        }

        if (allNumbered) {
          return (
            <ol key={blockIndex} className={blockIndex > 0 ? 'mt-2 list-decimal space-y-1 pl-5' : 'list-decimal space-y-1 pl-5'}>
              {lines.map((line, lineIndex) => (
                <li key={lineIndex}>{cleanNumbered(line)}</li>
              ))}
            </ol>
          )
        }

        if (image) {
          return (
            <p key={blockIndex} className={blockIndex > 0 ? 'mt-3' : undefined}>
              <a className="font-medium text-blue-600 underline dark:text-blue-400" href={image} target="_blank" rel="noreferrer">
                Open image
              </a>
            </p>
          )
        }

        return (
          <p key={blockIndex} className={blockIndex > 0 ? 'mt-3' : undefined}>
            {lines.join(' ')}
          </p>
        )
      })}
    </div>
  )
}
