export type ItemType = 'document' | 'warranty';
export type ItemStatus = 'active' | 'archived';
export type ComputedStatus = 'active' | 'expiring_soon' | 'expired' | 'no_expiry' | 'archived';

export interface AuthStatus {
  setupComplete: boolean;
  authenticated: boolean;
  username?: string;
}

export interface Category {
  id: string;
  name: string;
  itemType: 'document' | 'warranty' | 'both';
  color: string;
  icon: string;
  itemCount?: number;
  createdAt: string;
}

export interface Tag {
  id: string;
  name: string;
  itemCount?: number;
}

export interface Attachment {
  id: string;
  itemId: string;
  fileName: string;
  mimeType: string;
  sizeBytes: number;
  storageBackend: 'gdrive' | 'local';
  driveFileId?: string;
  driveWebViewLink?: string;
  createdAt: string;
}

export interface ItemRef {
  id: string;
  title: string;
  type: ItemType;
  status: ItemStatus;
  expiresAt?: string;
  createdAt: string;
}

export interface Item {
  id: string;
  type: ItemType;
  title: string;
  categoryId?: string;
  category?: Category;
  status: ItemStatus;
  expiresAt?: string;
  warningDays?: number[];
  notes: string;
  issuer?: string;
  docNumber?: string;
  issuedAt?: string;
  renewalUrl?: string;
  brand?: string;
  serialNumber?: string;
  vendor?: string;
  purchasedAt?: string;
  warrantyMonths?: number;
  purchasePriceCents?: number;
  currency?: string;
  renewedFromId?: string;
  renewedFrom?: ItemRef;
  renewedBy?: ItemRef;
  tags: Tag[];
  attachments: Attachment[];
  attachmentCount: number;
  computedStatus: ComputedStatus;
  daysRemaining?: number;
  effectiveWarningDays: number[];
  activeWarningThreshold?: number;
  createdAt: string;
  updatedAt: string;
}

export interface ItemPayload {
  type: ItemType;
  title: string;
  categoryId?: string | null;
  expiresAt?: string | null;
  warningDays?: number[];
  notes: string;
  issuer?: string;
  docNumber?: string;
  issuedAt?: string | null;
  renewalUrl?: string;
  brand?: string;
  serialNumber?: string;
  vendor?: string;
  purchasedAt?: string | null;
  warrantyMonths?: number | null;
  purchasePriceCents?: number | null;
  currency?: string;
  tags: string[];
}

export interface AppSettings {
  defaultWarningDays: number[];
  defaultCurrency: string;
  timezone: string;
}

export interface GDriveStatus {
  configured: boolean;
  connected: boolean;
  email?: string;
  folderId?: string;
  folderLink?: string;
  localPendingCount: number;
}

export interface DashboardSummary {
  totalActive: number;
  documentsActive: number;
  warrantiesActive: number;
  expiringSoon: number;
  expired: number;
  noExpiry: number;
  archived: number;
}

export interface DashboardResponse {
  summary: DashboardSummary;
  gdrive: GDriveStatus;
  expired: Item[];
  expiringSoon: Item[];
  upcoming: Item[];
}

export interface ScanStatus {
  aiConfigured: boolean;
  model?: string;
}

export interface AIScanResponse {
  suggestedType?: ItemType;
  title?: string;
  categoryName?: string;
  expiresAt?: string;
  issuedAt?: string;
  issuer?: string;
  docNumber?: string;
  renewalUrl?: string;
  purchasedAt?: string;
  warrantyMonths?: number;
  brand?: string;
  serialNumber?: string;
  vendor?: string;
  price?: string;
  currency?: string;
  rawText: string;
  engine: 'gemini';
  model?: string;
}
