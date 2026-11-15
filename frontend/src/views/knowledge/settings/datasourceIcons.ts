import gitlabIcon from '@/assets/img/datasource-gitlab.png'
import notionIcon from '@/assets/img/datasource-notion.ico'
import rssIcon from '@/assets/img/datasource-rss.svg'
import confluenceIcon from '@/assets/img/datasource-confluence.svg'
import seafileIcon from '@/assets/img/datasource-seafile.png'
import sharepointIcon from '@/assets/img/datasource-sharepoint.svg'
import gdriveIcon from '@/assets/img/datasource-gdrive.svg'
import webIcon from '@/assets/img/datasource-web.svg'

export const datasourceIconMap: Record<string, string> = {
  notion: notionIcon,
  rss: rssIcon,
  confluence: confluenceIcon,
  gitlab: gitlabIcon,
  seafile: seafileIcon,
  onedrive: sharepointIcon,
  google_drive: gdriveIcon,
  web_crawler: webIcon,
}

export function getDatasourceIconUrl(type: string): string | undefined {
  return datasourceIconMap[type]
}
