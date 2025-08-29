export interface Stock {
  id: string
  symbol: string
  name: string
  price?: number | null
  source: string
  created_at?: string
}