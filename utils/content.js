import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'

const parsers = [new MarkdownIt(), new MarkdownIt({html:true})]

// Preserve the two legacy Markdown modes, but sanitize all output at the same boundary.
export function contentRenderer(allowMarkup = false) {
  return {render(text) {
    return DOMPurify.sanitize(parsers[Number(allowMarkup)].render(text || ''), {
      USE_PROFILES:{html:true}, FORBID_TAGS:['style','form','input','button'], FORBID_ATTR:['style']
    })
  }}
}
