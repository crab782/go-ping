import { useState, useEffect } from 'react'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { scanAPI } from '@/api/scan'
import { formatDate } from '@/lib/utils'
import type { ScanHistory } from '@/types'

interface ScanHistoryItem extends ScanHistory {
  ip_range?: string
}

interface ScanHistoryResponse {
  histories: ScanHistoryItem[]
  total: number
  page: number
  size: number
}

const statusMap: Record<string, { label: string; className: string }> = {
  running: { label: '扫描中', className: 'text-blue-500' },
  completed: { label: '已完成', className: 'text-green-500' },
  failed: { label: '失败', className: 'text-red-500' },
}

export function ScanHistoryTable() {
  const [histories, setHistories] = useState<ScanHistoryItem[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [size] = useState(10)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    loadHistory()
  }, [page, size])

  const loadHistory = async () => {
    setLoading(true)
    try {
      const response = await scanAPI.getHistory(page, size) as ScanHistoryResponse
      setHistories(response.histories || [])
      setTotal(response.total || 0)
    } catch (error) {
      console.error('Failed to load scan history:', error)
    } finally {
      setLoading(false)
    }
  }

  const totalPages = Math.ceil(total / size)

  const getStatusDisplay = (status: string) => {
    const config = statusMap[status] || { label: status, className: '' }
    return <span className={config.className}>{config.label}</span>
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>扫描历史</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>扫描时间</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>进度</TableHead>
                <TableHead>发现设备数</TableHead>
                <TableHead>IP 范围</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center py-8">
                    加载中...
                  </TableCell>
                </TableRow>
              ) : histories.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center py-8 text-muted-foreground">
                    暂无扫描历史
                  </TableCell>
                </TableRow>
              ) : (
                histories.map((history) => (
                  <TableRow key={history.id}>
                    <TableCell>
                      {formatDate(history.started_at)}
                    </TableCell>
                    <TableCell>
                      {getStatusDisplay(history.status)}
                    </TableCell>
                    <TableCell>
                      {history.status === 'running'
                        ? `${(history.progress * 100).toFixed(1)}%`
                        : '-'}
                    </TableCell>
                    <TableCell>
                      {history.devices_found}
                    </TableCell>
                    <TableCell>
                      {history.ip_range || '-'}
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>

          {totalPages > 1 && (
            <div className="flex items-center justify-between">
              <span className="text-sm text-muted-foreground">
                共 {total} 条记录
              </span>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page <= 1}
                  onClick={() => setPage(page - 1)}
                >
                  上一页
                </Button>
                <span className="flex items-center text-sm">
                  {page} / {totalPages}
                </span>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= totalPages}
                  onClick={() => setPage(page + 1)}
                >
                  下一页
                </Button>
              </div>
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  )
}

export default ScanHistoryTable
