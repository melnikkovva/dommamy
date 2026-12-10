import { downloadCheck } from '../api/help'
import { errorText } from '../api/client'
import { useToast } from './Toast'

export default function CheckLink({ url }: { url: string }) {
  const toast = useToast()
  if (!url) return <>—</>

  if (url.startsWith('/api/help/checks/')) {
    return (
      <button
        type="button"
        className="btn"
        onClick={() => downloadCheck(url).catch((err) => toast(errorText(err), true))}
      >
        Скачать чек
      </button>
    )
  }

  if (/^https?:\/\//i.test(url)) {
    return <a href={url} target="_blank" rel="noreferrer">Открыть ссылку</a>
  }

  return <>{url}</>
}