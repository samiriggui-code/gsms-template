import feishuIcon from '@/assets/img/datasource-feishu.ico'
import gitlabIcon from '@/assets/img/datasource-gitlab.png'
import larkIcon from '@/assets/img/datasource-lark.svg'
import notionIcon from '@/assets/img/datasource-notion.ico'
import yuqueIcon from '@/assets/img/datasource-yuque.ico'
import rssIcon from '@/assets/img/datasource-rss.svg'
import confluenceIcon from '@/assets/img/datasource-confluence.svg'
import dingtalkIcon from '@/assets/img/im/dingtalk.svg'
import imaIcon from '@/assets/img/datasource-ima.png'
import seafileIcon from '@/assets/img/datasource-seafile.png'
import sharepointIcon from '@/assets/img/datasource-sharepoint.svg'
import gdriveIcon from '@/assets/img/datasource-gdrive.svg'
import webIcon from '@/assets/img/datasource-web.svg'

export const datasourceIconMap: Record<string, string> = {
  feishu: feishuIcon,
  lark: larkIcon,
  // Drive (云盘) connectors reuse the wiki icons - same product, same brand.
  feishu_drive: feishuIcon,
  lark_drive: larkIcon,
  notion: notionIcon,
  yuque: yuqueIcon,
  dingtalk: dingtalkIcon,
  rss: rssIcon,
  confluence: confluenceIcon,
  gitlab: gitlabIcon,
  ima: imaIcon,
  seafile: seafileIcon,
  onedrive: sharepointIcon,
  google_drive: gdriveIcon,
  web_crawler: webIcon,
}

export function getDatasourceIconUrl(type: string): string | undefined {
  return datasourceIconMap[type]
}
