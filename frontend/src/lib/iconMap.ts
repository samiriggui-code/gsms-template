/**
 * Noms d'icônes TDesign (t-icon) → icônes Lucide.
 * Sert à migrer les écrans où le nom d'icône est une donnée (menus, rôles, outils)
 * via <AppIcon :name="…" />. Pour une icône fixe, importer directement l'icône Lucide.
 */
import type { Component } from 'vue'
import {
  Plus, Sparkles, LayoutGrid, ArrowLeft, ArrowRight, CircleArrowRight, ArrowUpRight, ArrowUp,
  Paperclip, Eye, Cast, BookOpen, ChartColumn, ChartScatter, ChartLine, MessageSquare,
  MessageSquarePlus, MessageCircle, MessageCircleQuestion, MessagesSquare, Check, CircleCheck,
  CircleCheckBig, ChevronDown, ChevronLeft, ChevronsLeft, ChevronRight, ChevronsRight, ChevronUp,
  Eraser, X, CircleX, Cloud, CloudDownload, Code, LayoutDashboard, Copy, MousePointer2, Trash2,
  BadgePercent, Download, Pencil, SquarePen, Ellipsis, CornerDownLeft, CircleAlert, TriangleAlert,
  Puzzle, File, FilePlus, Files, FileSearch, FileQuestion, FileText, Filter, ArrowUpDown, Focus,
  Folder, FolderPlus, FolderOpen, AlignVerticalJustifyCenter, GitBranch, CircleHelp, History, Home,
  Image, ImageOff, Info, Globe, Undo2, Keyboard, Lightbulb, LoaderCircle, Link, MapPin, Lock,
  LogOut, Mail, CircleMinus, MoreHorizontal, Bell, CirclePause, Pin, PinOff, CirclePlay, Power,
  QrCode, ListOrdered, RefreshCw, Workflow, ListTree, RotateCw, ScanLine, Search, ShieldCheck,
  Server, Settings, Settings2, Share2, Volume2, Star, Square, CircleStop, Terminal, Sigma, Tag,
  ThumbsUp, Clock, Wrench, Network, Upload, User, UserPlus, CircleUser, UserX, Users, Video, List,
  LayoutGrid as Grid, AppWindow, ZoomIn, ZoomOut, Bot, Package, Zap, Bookmark, ListChecks,
  SquareCheck, Columns2, Database, FileCode, FileSpreadsheet, ClipboardPaste, FileType, Presentation,
  FolderSymlink, Layers, Camera, Store, Sun, Bold, Italic, Strikethrough, Wallet, Building2,
  UserCheck, Headset, Gauge, Library, Hammer, Text, WrapText, Play, Pause, Maximize, Minimize,
  Minus, Mic, WifiOff, KeyRound,
} from '@lucide/vue'

export const ICON_MAP: Record<string, Component> = {
  add: Plus, rollback: Undo2, 'ai-edit': Sparkles, 'ai-edit-1': Sparkles, app: LayoutGrid, 'arrow-left': ArrowLeft,
  'arrow-right': ArrowRight, 'arrow-right-circle': CircleArrowRight, 'arrow-right-up': ArrowUpRight,
  'arrow-up': ArrowUp, 'arrow-up-right': ArrowUpRight, attach: Paperclip, browse: Eye, cast: Cast,
  catalog: BookOpen, 'chart-bar': ChartColumn, 'chart-bubble': ChartScatter, 'chart-line': ChartLine,
  chat: MessageSquare, 'chat-add': MessageSquarePlus, 'chat-bubble': MessageCircle,
  'chat-bubble-help': MessageCircleQuestion, 'chat-message': MessagesSquare, check: Check,
  'check-circle': CircleCheck, 'check-circle-filled': CircleCheckBig, 'chevron-down': ChevronDown,
  'chevron-left': ChevronLeft, 'chevron-left-double': ChevronsLeft, 'chevron-right': ChevronRight,
  'chevron-right-double': ChevronsRight, 'chevron-up': ChevronUp, clear: Eraser, close: X,
  'close-circle': CircleX, 'close-circle-filled': CircleX, cloud: Cloud, 'cloud-download': CloudDownload,
  code: Code, 'control-platform': LayoutDashboard, copy: Copy, cursor: MousePointer2, delete: Trash2,
  discount: BadgePercent, download: Download, edit: Pencil, 'edit-1': SquarePen, ellipsis: Ellipsis,
  enter: CornerDownLeft, error: CircleAlert, 'error-circle': CircleAlert, 'error-circle-filled': CircleAlert,
  'error-triangle': TriangleAlert, extension: Puzzle, file: File, 'file-add': FilePlus, 'file-copy': Files,
  'file-search': FileSearch, 'file-unknown': FileQuestion, 'file-view': FileText, filter: Filter,
  'filter-sort': ArrowUpDown, focus: Focus, folder: Folder, 'folder-add': FolderPlus,
  'folder-open': FolderOpen, 'format-vertical-align-center': AlignVerticalJustifyCenter,
  'git-branch': GitBranch, 'help-circle': CircleHelp, history: History, home: Home, image: Image,
  'image-error': ImageOff, 'info-circle': Info, 'info-circle-filled': Info, internet: Globe, jump: Undo2,
  key: KeyRound, keyboard: Keyboard, lightbulb: Lightbulb, 'line-height': WrapText, link: Link, loading: LoaderCircle,
  location: MapPin, 'lock-on': Lock, logout: LogOut, mail: Mail, 'minus-circle': CircleMinus,
  more: MoreHorizontal, notification: Bell, 'pause-circle': CirclePause, pin: Pin, 'pin-filled': PinOff,
  'play-circle': CirclePlay, poweroff: Power, qrcode: QrCode, queue: ListOrdered, refresh: RefreshCw,
  relation: Workflow, 'root-list': ListTree, rotation: RotateCw, scan: ScanLine, search: Search,
  secured: ShieldCheck, server: Server, setting: Settings, 'setting-1': Settings2, share: Share2,
  sound: Volume2, star: Star, stop: Square, 'stop-circle': CircleStop, swap: ArrowUpDown,
  'system-code': Terminal, 'system-sum': Sigma, tag: Tag, 'thumb-up': ThumbsUp, time: Clock,
  tools: Wrench, 'tree-list': Network, upload: Upload, user: User, 'user-add': UserPlus,
  'user-circle': CircleUser, 'user-clear': UserX, usergroup: Users, 'usergroup-add': UserPlus,
  video: Video, 'view-list': List, 'view-module': Grid, window: AppWindow, 'zoom-in': ZoomIn,
  'zoom-out': ZoomOut, play: Play, pause: Pause, fullscreen: Maximize, 'fullscreen-exit': Minimize,
  remove: Minus, microphone: Mic, 'wifi-off': WifiOff,
  // noms propres à GsKnora (menus, outils)
  agent: Bot, robot: Bot, artifact: Package, assistant: Sparkles, automation: Zap, 'book-open': BookOpen,
  bookmark: Bookmark, bulletpoint: ListChecks, 'check-rectangle': SquareCheck, 'column-layout': Columns2,
  'data-base': Database, 'file-code': FileCode, 'file-excel': FileSpreadsheet, 'file-paste': ClipboardPaste,
  'file-pdf': FileType, 'file-powerpoint': Presentation, 'file-word': FileText, 'folder-shared': FolderSymlink,
  layers: Layers, 'list-numbered': ListOrdered, organization: Building2, pilotage: Gauge,
  screenshot: Camera, 'shop-1': Store, sunny: Sun, 'textformat-bold': Bold, 'textformat-italic': Italic,
  'textformat-strikethrough': Strikethrough, toolbox: Hammer, 'user-safety': UserCheck,
  'user-talk': Headset, wallet: Wallet, zhishiku: Library, textformat: Text,
}

export function resolveIcon(name?: string | null): Component | undefined {
  return name ? ICON_MAP[name] : undefined
}
