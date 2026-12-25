<template>
  <div class="visit-stats">
    <div class="card padding-normal visit-stats-header">
      <div class="visit-stats-heading">
        <h1>{{ $t("stats.title") }}</h1>
        <p class="visit-stats-description">{{ $t("stats.description") }}</p>
      </div>
      <div class="visit-stats-actions">
        <div class="visit-stats-range" role="group" :aria-label="$t('stats.rangeLabel')">
          <button
            v-for="option in rangeOptions"
            :key="option"
            type="button"
            class="button button--flat"
            :class="{ 'range-active': days === option }"
            :disabled="loading"
            @click="changeRange(option)"
          >
            {{ rangeLabel(option) }}
          </button>
        </div>
        <button type="button" class="button button--flat" :disabled="loading" @click="refreshAll">
          <i class="material-symbols" :class="{ spin: loading }" aria-hidden="true">refresh</i>
          <span>{{ $t("stats.refresh") }}</span>
        </button>
        <button type="button" class="button button--flat" :disabled="exporting" @click="exportCsv">
          <i class="material-symbols" aria-hidden="true">download</i>
          <span>{{ $t("stats.exportCsv") }}</span>
        </button>
      </div>
    </div>

    <div v-if="overview && !overview.enabled" class="card padding-normal visit-stats-notice">
      <i class="material-symbols" aria-hidden="true">info</i>
      <span>{{ $t("stats.disabledNotice") }}</span>
    </div>

    <div v-if="overview" class="visit-stats-summary">
      <div class="card padding-normal summary-card summary-card--blue">
        <i class="summary-icon material-symbols" aria-hidden="true">visibility</i>
        <div class="summary-info">
          <span class="summary-label">{{ $t("stats.todayPv") }}</span>
          <strong class="summary-value">{{ overview.today.pv }}</strong>
          <span class="summary-sub">{{ $t("stats.yesterdayValue", { value: overview.yesterday.pv }) }}</span>
        </div>
      </div>
      <div class="card padding-normal summary-card summary-card--purple">
        <i class="summary-icon material-symbols" aria-hidden="true">group</i>
        <div class="summary-info">
          <span class="summary-label">{{ $t("stats.todayUv") }}</span>
          <strong class="summary-value">{{ overview.today.uv }}</strong>
          <span class="summary-sub">{{ $t("stats.yesterdayValue", { value: overview.yesterday.uv }) }}</span>
        </div>
      </div>
      <div class="card padding-normal summary-card summary-card--green">
        <i class="summary-icon material-symbols" aria-hidden="true">download</i>
        <div class="summary-info">
          <span class="summary-label">{{ $t("stats.todayDownloads") }}</span>
          <strong class="summary-value">{{ overview.today.downloads }}</strong>
          <span class="summary-sub">{{ $t("stats.yesterdayValue", { value: overview.yesterday.downloads }) }}</span>
        </div>
      </div>
      <div class="card padding-normal summary-card summary-card--cyan">
        <i class="summary-icon material-symbols" aria-hidden="true">bar_chart</i>
        <div class="summary-info">
          <span class="summary-label">{{ $t("stats.totalPv") }}</span>
          <strong class="summary-value">{{ overview.total.pv }}</strong>
          <span class="summary-sub">{{ $t("stats.retention", { days: overview.retentionDays }) }}</span>
        </div>
      </div>
      <div class="card padding-normal summary-card summary-card--orange">
        <i class="summary-icon material-symbols" aria-hidden="true">insights</i>
        <div class="summary-info">
          <span class="summary-label">{{ $t("stats.totalUv") }}</span>
          <strong class="summary-value">{{ overview.total.uv }}</strong>
          <span class="summary-sub">{{ $t("stats.totalDownloadsValue", { value: overview.total.downloads }) }}</span>
        </div>
      </div>
    </div>

    <div v-if="overview" class="card padding-normal">
      <div class="section-header">
        <div>
          <h2>{{ $t("stats.dailyTitle") }}</h2>
          <p class="section-hint">{{ $t("stats.dailyHintWithPeak", { days: overview.days, peak: maxDailyPv }) }}</p>
        </div>
        <div class="view-switch" role="group" :aria-label="$t('stats.dailyTitle')">
          <button
            type="button"
            class="view-switch-btn"
            :class="{ active: dailyView === 'chart' }"
            @click="dailyView = 'chart'"
          >
            <i class="material-symbols" aria-hidden="true">bar_chart</i>
            <span>{{ $t("stats.dailyViewChart") }}</span>
          </button>
          <button
            type="button"
            class="view-switch-btn"
            :class="{ active: dailyView === 'table' }"
            @click="dailyView = 'table'"
          >
            <i class="material-symbols" aria-hidden="true">table_rows</i>
            <span>{{ $t("stats.dailyViewTable") }}</span>
          </button>
        </div>
      </div>

      <template v-if="dailyView === 'chart'">
        <div class="daily-chart-wrap">
          <span class="daily-y-label daily-y-label--max">{{ maxDailyPv }}</span>
          <span class="daily-y-label daily-y-label--mid">{{ Math.round(maxDailyPv / 2) }}</span>
          <span class="daily-y-label daily-y-label--zero">{{ zeroLabel }}</span>
          <div class="daily-chart" role="img" :aria-label="$t('stats.chartAria')">
            <div
              v-for="(row, index) in overview.daily"
              :key="row.day"
              class="daily-bar-column"
              :title="`${row.day} ${$t('stats.pv')}: ${row.pv} / ${$t('stats.uv')}: ${row.uv} / ${$t('stats.downloads')}: ${row.downloads}`"
            >
              <div class="daily-bar-track">
                <div class="daily-bar daily-bar-pv" :style="{ height: barHeight(row.pv) }"></div>
                <div class="daily-bar daily-bar-uv" :style="{ height: barHeight(row.uv) }"></div>
                <div class="daily-bar daily-bar-downloads" :style="{ height: barHeight(row.downloads) }"></div>
              </div>
              <span class="daily-bar-label">{{ showDayLabel(index) ? shortDay(row.day) : "" }}</span>
            </div>
          </div>
        </div>
        <div class="daily-footer">
          <div class="daily-legend">
            <span class="legend-item"><i class="legend-dot legend-dot-pv"></i>{{ $t("stats.pv") }}</span>
            <span class="legend-item"><i class="legend-dot legend-dot-uv"></i>{{ $t("stats.uv") }}</span>
            <span class="legend-item"><i class="legend-dot legend-dot-downloads"></i>{{ $t("stats.downloads") }}</span>
          </div>
          <span class="daily-totals">{{ $t("stats.rangeTotals", { days: overview.days, pv: dailyTotals.pv, downloads: dailyTotals.downloads }) }}</span>
        </div>
      </template>

      <div v-else class="table-wrapper daily-table-wrapper">
        <table class="stats-table">
          <thead>
            <tr>
              <th>{{ $t("stats.date") }}</th>
              <th class="num">{{ $t("stats.pv") }}</th>
              <th class="num">{{ $t("stats.uv") }}</th>
              <th class="num">{{ $t("stats.downloads") }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in dailyRowsNewestFirst" :key="row.day">
              <td>{{ row.day }}</td>
              <td class="num">{{ row.pv }}</td>
              <td class="num">{{ row.uv }}</td>
              <td class="num">{{ row.downloads }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <div v-if="overview" class="visit-stats-columns">
      <div class="card padding-normal">
        <div class="dist-header">
          <i class="dist-header-icon dist-header-icon--source material-symbols" aria-hidden="true">language</i>
          <div>
            <h2>{{ $t("stats.sourcesTitle") }}</h2>
            <p class="section-hint">{{ $t("stats.sourcesHint", { days: overview.days }) }}</p>
          </div>
        </div>
        <div v-if="overview.sources.length > 0" class="dist-list">
          <div v-for="item in overview.sources" :key="item.source" class="dist-row">
            <div class="dist-row-head">
              <span class="dist-label" :title="item.source">{{ displaySource(item.source) }}</span>
              <span class="dist-values">{{ $t("stats.distSummary", { pv: item.pv, uv: item.uv }) }}</span>
            </div>
            <div class="dist-track">
              <span class="dist-fill dist-fill-source" :style="{ width: barWidth(item.pv, maxSourcePv) }"></span>
            </div>
          </div>
        </div>
        <p v-else class="empty-cell dist-empty">{{ $t("stats.noData") }}</p>
      </div>

      <div class="card padding-normal">
        <div class="dist-header">
          <i class="dist-header-icon dist-header-icon--location material-symbols" aria-hidden="true">location_on</i>
          <div>
            <h2>{{ $t("stats.locationsTitle") }}</h2>
            <p class="section-hint">{{ $t("stats.locationsHint", { days: overview.days }) }}</p>
          </div>
        </div>
        <div v-if="overview.locations?.length > 0" class="dist-list">
          <div v-for="item in overview.locations" :key="item.location || 'unknown'" class="dist-row">
            <div class="dist-row-head">
              <span class="dist-label" :title="item.location">{{ displayLocation(item.location) }}</span>
              <span class="dist-values">{{ $t("stats.distSummary", { pv: item.pv, uv: item.uv }) }}</span>
            </div>
            <div class="dist-track">
              <span class="dist-fill dist-fill-location" :style="{ width: barWidth(item.pv, maxLocationPv) }"></span>
            </div>
          </div>
        </div>
        <p v-else class="empty-cell dist-empty">{{ $t("stats.noData") }}</p>
      </div>

      <div class="card padding-normal">
        <div class="dist-header">
          <i class="dist-header-icon dist-header-icon--download material-symbols" aria-hidden="true">download</i>
          <div>
            <h2>{{ $t("stats.topDownloadsTitle") }}</h2>
            <p class="section-hint">{{ $t("stats.topDownloadsHint", { days: overview.days }) }}</p>
          </div>
        </div>
        <div v-if="overview.topDownloads.length > 0" class="dist-list">
          <div v-for="item in overview.topDownloads" :key="item.detail" class="dist-row">
            <div class="dist-row-head">
              <span class="dist-label" :title="item.detail">{{ displayDetail(item.detail) }}</span>
              <span class="dist-values">{{ $t("stats.downloadCount", { count: item.count }) }}</span>
            </div>
            <div class="dist-track">
              <span class="dist-fill dist-fill-download" :style="{ width: barWidth(item.count, maxDownloadCount) }"></span>
            </div>
          </div>
        </div>
        <p v-else class="empty-cell dist-empty">{{ $t("stats.noData") }}</p>
      </div>
    </div>

    <div class="card padding-normal">
      <div class="section-header">
        <div>
          <h2>{{ $t("stats.recordsTitle") }}</h2>
          <p class="section-hint">{{ $t("stats.recordsHint", { total: visitsTotal }) }}</p>
        </div>
      </div>

      <form class="visit-stats-filters" @submit.prevent="applyFilters">
        <label class="filter-field">
          <span>{{ $t("stats.filterFrom") }}</span>
          <input v-model="filters.from" type="date" class="input" />
        </label>
        <label class="filter-field">
          <span>{{ $t("stats.filterTo") }}</span>
          <input v-model="filters.to" type="date" class="input" />
        </label>
        <label class="filter-field">
          <span>{{ $t("stats.filterType") }}</span>
          <select v-model="filters.type" class="input">
            <option value="">{{ $t("stats.filterAll") }}</option>
            <option value="visit">{{ $t("stats.filterVisit") }}</option>
            <option value="download">{{ $t("stats.filterDownload") }}</option>
          </select>
        </label>
        <label class="filter-field">
          <span>{{ $t("stats.filterIp") }}</span>
          <input v-model.trim="filters.ip" type="text" class="input" :placeholder="$t('stats.filterIpPlaceholder')" />
        </label>
        <label class="filter-field">
          <span>{{ $t("stats.filterSource") }}</span>
          <input v-model.trim="filters.source" type="text" class="input" :placeholder="$t('stats.filterSourcePlaceholder')" />
        </label>
        <div class="filter-actions">
          <button type="submit" class="button button--flat" :disabled="visitsLoading">
            <i class="material-symbols" aria-hidden="true">search</i>
            <span>{{ $t("stats.search") }}</span>
          </button>
          <button type="button" class="button button--flat" :disabled="visitsLoading" @click="resetFilters">
            <span>{{ $t("stats.reset") }}</span>
          </button>
        </div>
      </form>

      <div class="table-wrapper records-table-wrapper">
        <table class="stats-table records-table">
          <colgroup>
            <col class="col-time" />
            <col class="col-type" />
            <col class="col-ip" />
            <col class="col-location" />
            <col class="col-source" />
            <col />
          </colgroup>
          <thead>
            <tr>
              <th>{{ $t("stats.time") }}</th>
              <th>{{ $t("stats.type") }}</th>
              <th>{{ $t("stats.ip") }}</th>
              <th>{{ $t("stats.location") }}</th>
              <th>{{ $t("stats.source") }}</th>
              <th>{{ $t("stats.pageOrDetail") }}</th>
            </tr>
          </thead>
          <tbody v-if="visits.length > 0">
            <tr v-for="item in visits" :key="item.id">
              <td class="nowrap">{{ formatTime(item.createdAt) }}</td>
              <td>
                <span class="type-badge" :class="item.eventType === 'download' ? 'type-download' : 'type-visit'">
                  {{ item.eventType === "download" ? $t("stats.filterDownload") : $t("stats.filterVisit") }}
                </span>
              </td>
              <td class="nowrap ip-cell">{{ item.ip || "-" }}</td>
              <td class="cell-ellipsis" :title="item.location">{{ item.location || $t("stats.unknown") }}</td>
              <td class="cell-ellipsis" :title="item.referrer || item.source">{{ displaySource(item.source) }}</td>
              <td class="cell-ellipsis path-cell" :title="item.eventType === 'download' ? item.detail : item.path">
                <template v-if="item.eventType === 'download'">
                  <span v-if="item.detail">{{ item.detail }}</span>
                  <span v-else>{{ $t("stats.unknown") }}</span>
                </template>
                <template v-else>{{ item.path }}</template>
              </td>
            </tr>
          </tbody>
          <tbody v-else>
            <tr>
              <td colspan="6" class="empty-cell">
                {{ visitsLoading ? $t("stats.loading") : $t("stats.noData") }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="visitsTotal > 0" class="pagination">
        <button type="button" class="button button--flat" :disabled="visitsPage <= 1 || visitsLoading" @click="changePage(visitsPage - 1)">
          {{ $t("stats.prevPage") }}
        </button>
        <span>{{ $t("stats.pageOf", { page: visitsPage, pages: visitsPages }) }}</span>
        <button type="button" class="button button--flat" :disabled="visitsPage >= visitsPages || visitsLoading" @click="changePage(visitsPage + 1)">
          {{ $t("stats.nextPage") }}
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { statsApi } from "@/api";
import { notify } from "@/notify";

const defaultFilters = () => ({ from: "", to: "", type: "", ip: "", source: "" });

export default {
  name: "VisitStats",
  data() {
    return {
      days: 7,
      zeroLabel: "0",
      rangeOptions: [7, 30, 90],
      dailyView: "chart",
      overview: null,
      loading: false,
      exporting: false,
      visits: [],
      visitsTotal: 0,
      visitsPage: 1,
      visitsPages: 1,
      visitsLimit: 20,
      visitsLoading: false,
      filters: defaultFilters(),
    };
  },
  computed: {
    dailyRowsNewestFirst() {
      if (!this.overview?.daily) return [];
      return [...this.overview.daily].reverse();
    },
    maxDailyValue() {
      const daily = this.overview?.daily || [];
      const values = daily.flatMap((row) => [row.pv, row.uv, row.downloads]);
      return Math.max(1, ...values);
    },
    maxDailyPv() {
      return this.maxDailyValue;
    },
    dailyTotals() {
      const daily = this.overview?.daily || [];
      return {
        pv: daily.reduce((sum, row) => sum + (row.pv || 0), 0),
        downloads: daily.reduce((sum, row) => sum + (row.downloads || 0), 0),
      };
    },
    maxSourcePv() {
      return Math.max(1, ...(this.overview?.sources || []).map((row) => row.pv));
    },
    maxLocationPv() {
      return Math.max(1, ...(this.overview?.locations || []).map((row) => row.pv));
    },
    maxDownloadCount() {
      return Math.max(1, ...(this.overview?.topDownloads || []).map((row) => row.count));
    },
  },
  mounted() {
    this.refreshAll();
  },
  methods: {
    rangeLabel(option) {
      if (option === 7) return this.$t("stats.range7");
      if (option === 30) return this.$t("stats.range30");
      return this.$t("stats.range90");
    },

    async refreshAll() {
      await Promise.all([this.loadOverview(), this.loadVisits(1)]);
    },
    async changeRange(days) {
      this.days = days;
      await this.loadOverview();
    },
    async loadOverview() {
      this.loading = true;
      try {
        this.overview = await statsApi.getOverview(this.days);
      } catch (err) {
        console.error(err);
        notify.showError(err?.message || this.$t("stats.loadFailed"));
      } finally {
        this.loading = false;
      }
    },
    async loadVisits(page = this.visitsPage) {
      this.visitsLoading = true;
      try {
        const params = {
          page,
          limit: this.visitsLimit,
          from: this.filters.from,
          to: this.filters.to,
          type: this.filters.type,
          ip: this.filters.ip,
          source: this.filters.source,
        };
        const data = await statsApi.listVisits(params);
        this.visits = data.items || [];
        this.visitsTotal = data.total || 0;
        this.visitsPage = data.page || 1;
        this.visitsPages = data.totalPages || 1;
      } catch (err) {
        console.error(err);
        notify.showError(err?.message || this.$t("stats.loadFailed"));
      } finally {
        this.visitsLoading = false;
      }
    },
    applyFilters() {
      this.loadVisits(1);
    },
    resetFilters() {
      this.filters = defaultFilters();
      this.loadVisits(1);
    },
    changePage(page) {
      if (page < 1 || page > this.visitsPages) return;
      this.loadVisits(page);
    },
    async exportCsv() {
      this.exporting = true;
      try {
        await statsApi.downloadExport({
          from: this.filters.from,
          to: this.filters.to,
          type: this.filters.type,
          ip: this.filters.ip,
          source: this.filters.source,
        });
      } catch (err) {
        console.error(err);
        notify.showError(err?.message || this.$t("stats.exportFailed"));
      } finally {
        this.exporting = false;
      }
    },
    barHeight(value) {
      if (!value) return "2px";
      const percent = Math.min(100, Math.max(4, Math.round((value / this.maxDailyValue) * 100)));
      return `${percent}%`;
    },
    barWidth(value, max) {
      if (!value) return "0%";
      const percent = Math.min(100, Math.max(4, Math.round((value / Math.max(1, max)) * 100)));
      return `${percent}%`;
    },
    shortDay(day) {
      if (!day) return "";
      return day.slice(5);
    },
    showDayLabel(index) {
      const list = this.overview?.daily || [];
      if (index === list.length - 1) return true;
      const step = this.days <= 7 ? 1 : this.days <= 30 ? 3 : 7;
      return index % step === 0;
    },
    formatTime(unix) {
      if (!unix) return "";
      const date = new Date(unix * 1000);
      const pad = (n) => String(n).padStart(2, "0");
      return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
    },
    displaySource(source) {
      return source || this.$t("stats.direct");
    },
    displayDetail(detail) {
      return detail || "/";
    },
    displayLocation(location) {
      return location || this.$t("stats.unknown");
    },
  },
};
</script>

<style scoped>
.visit-stats {
  width: 100%;
  max-width: 1120px;
  margin: 0 auto;
  padding: 0.25rem 0.25rem 2.5rem;
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-sizing: border-box;
}

.visit-stats-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.visit-stats-heading h1 {
  margin: 0;
  font-size: 1.25rem;
}

.visit-stats-description {
  margin: 4px 0 0;
  color: var(--textSecondary);
  font-size: 13px;
}

.visit-stats-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.visit-stats-range {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border-radius: 10px;
  background: var(--surfaceSecondary);
}

.visit-stats-range .button,
.visit-stats-actions .button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 32px;
  border-radius: 8px;
  font-size: 13px;
}

.visit-stats-range .range-active {
  background: linear-gradient(90deg, #2cabff, #06a7ff);
  color: #fff;
}

.visit-stats-notice {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #b26a00;
  background: #fff8e6;
}

.visit-stats-summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
}

.summary-card {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  min-width: 0;
  border-top: 3px solid #06a7ff;
}

.summary-card--blue { border-top-color: #06a7ff; }
.summary-card--purple { border-top-color: #7c5cff; }
.summary-card--green { border-top-color: #28b463; }
.summary-card--cyan { border-top-color: #17b8c4; }
.summary-card--orange { border-top-color: #ff9f1a; }

.summary-icon {
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 10px;
  font-size: 20px;
  color: #06a7ff;
  background: rgb(6 167 255 / 10%);
}

.summary-card--purple .summary-icon { color: #7c5cff; background: rgb(124 92 255 / 10%); }
.summary-card--green .summary-icon { color: #28b463; background: rgb(40 180 99 / 12%); }
.summary-card--cyan .summary-icon { color: #17b8c4; background: rgb(23 184 196 / 12%); }
.summary-card--orange .summary-icon { color: #ff9f1a; background: rgb(255 159 26 / 12%); }

.summary-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.summary-label {
  color: var(--textSecondary);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.summary-value {
  font-size: 24px;
  line-height: 1.15;
  color: var(--textPrimary);
  font-variant-numeric: tabular-nums;
}

.summary-sub {
  color: var(--textSecondary);
  font-size: 11px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.section-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.visit-stats h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}

.section-hint {
  margin: 3px 0 10px;
  color: var(--textSecondary);
  font-size: 12px;
}

.view-switch {
  display: inline-flex;
  padding: 2px;
  gap: 2px;
  border-radius: 8px;
  background: var(--surfaceSecondary);
  flex-shrink: 0;
}

.view-switch-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-height: 28px;
  padding: 0 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--textSecondary);
  font-family: inherit;
  font-size: 12px;
  cursor: pointer;
}

.view-switch-btn .material-symbols {
  font-size: 15px;
}

.view-switch-btn.active {
  background: #fff;
  color: #06a7ff;
  box-shadow: 0 1px 3px rgb(31 35 41 / 12%);
}

.daily-chart-wrap {
  position: relative;
  padding: 4px 0 0 30px;
}

.daily-y-label {
  position: absolute;
  left: 0;
  color: #a9b2c0;
  font-size: 11px;
  line-height: 1;
}

.daily-y-label--max { top: 6px; }
.daily-y-label--mid { top: 50%; }
.daily-y-label--zero { bottom: 24px; }

.daily-chart {
  display: flex;
  align-items: flex-end;
  gap: 4px;
  height: 190px;
  padding: 8px 2px 0;
  overflow-x: auto;
  border-bottom: 1px solid var(--divider);
  background-image: linear-gradient(to top, #eef0f5 1px, transparent 1px);
  background-size: 100% 25%;
}

.daily-bar-column {
  flex: 1 1 0;
  min-width: 8px;
  max-width: 64px;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  gap: 4px;
}

.daily-bar-track {
  width: 100%;
  flex: 1;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  gap: 2px;
}

.daily-bar {
  flex: 1;
  max-width: 10px;
  min-width: 3px;
  border-radius: 3px 3px 0 0;
  transition: height 0.2s ease;
}

.daily-bar-pv { background: linear-gradient(180deg, #3bb4ff, #06a7ff); }
.daily-bar-uv { background: linear-gradient(180deg, #9a82ff, #7c5cff); }
.daily-bar-downloads { background: linear-gradient(180deg, #4ed18a, #28b463); }

.daily-bar-label {
  min-height: 14px;
  color: var(--textSecondary);
  font-size: 11px;
  white-space: nowrap;
}

.daily-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: 10px;
}

.daily-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  font-size: 12px;
  color: var(--textSecondary);
}

.daily-totals {
  color: var(--textSecondary);
  font-size: 12px;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.legend-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.legend-dot-pv { background: #06a7ff; }
.legend-dot-uv { background: #7c5cff; }
.legend-dot-downloads { background: #28b463; }

.visit-stats-columns {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.dist-header {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  margin-bottom: 12px;
}

.dist-header .section-hint {
  margin: 2px 0 0;
}

.dist-header-icon {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 9px;
  font-size: 18px;
}

.dist-header-icon--source { color: #06a7ff; background: rgb(6 167 255 / 10%); }
.dist-header-icon--location { color: #7c5cff; background: rgb(124 92 255 / 10%); }
.dist-header-icon--download { color: #28b463; background: rgb(40 180 99 / 12%); }

.dist-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 250px;
  overflow-y: auto;
  padding-right: 2px;
}

.dist-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.dist-row-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  font-size: 13px;
}

.dist-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--textPrimary);
  font-weight: 500;
}

.dist-values {
  flex-shrink: 0;
  color: var(--textSecondary);
  font-size: 12px;
  white-space: nowrap;
}

.dist-track {
  width: 100%;
  height: 7px;
  border-radius: 999px;
  background: var(--surfaceSecondary);
  overflow: hidden;
}

.dist-fill {
  display: block;
  height: 100%;
  min-width: 2px;
  border-radius: 999px;
  transition: width 0.25s ease;
}

.dist-fill-source { background: linear-gradient(90deg, #4db8ff, #06a7ff); }
.dist-fill-location { background: linear-gradient(90deg, #9a82ff, #7c5cff); }
.dist-fill-download { background: linear-gradient(90deg, #4ed18a, #28b463); }

.dist-empty {
  margin: 0;
  padding: 24px 8px;
  text-align: center;
}

.visit-stats-filters {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  align-items: end;
  gap: 8px;
  margin: 4px 0 12px;
}

.filter-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  color: var(--textSecondary);
  font-size: 12px;
}

.filter-field .input {
  height: 34px;
  min-height: 34px;
  box-sizing: border-box;
}

.filter-actions {
  display: flex;
  gap: 6px;
  align-items: center;
}

.filter-actions .button {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 34px;
  font-size: 13px;
}

.table-wrapper {
  width: 100%;
  overflow-x: auto;
}

.daily-table-wrapper {
  max-height: 300px;
  overflow-y: auto;
  border: 1px solid var(--divider);
  border-radius: 10px;
}

.records-table-wrapper {
  border: 1px solid var(--divider);
  border-radius: 10px;
}

.stats-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.stats-table th,
.stats-table td {
  padding: 10px 12px;
  text-align: left;
  border-bottom: 1px solid var(--divider);
  vertical-align: middle;
}

.stats-table th {
  position: sticky;
  top: 0;
  z-index: 1;
  background: #f4f7fb;
  color: #4e5969;
  font-size: 12px;
  font-weight: 500;
  white-space: nowrap;
}

.stats-table tbody tr:hover {
  background: #f7fbff;
}

.stats-table tbody tr:last-child td {
  border-bottom: 0;
}

.stats-table .num {
  text-align: right;
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.stats-table .nowrap {
  white-space: nowrap;
  font-variant-numeric: tabular-nums;
}

.records-table {
  table-layout: fixed;
}

.records-table .col-time { width: 152px; }
.records-table .col-type { width: 62px; }
.records-table .col-ip { width: 112px; }
.records-table .col-location { width: 130px; }
.records-table .col-source { width: 118px; }

.ip-cell {
  font-family: Consolas, Monaco, monospace;
  font-size: 12px;
  color: #4e5969;
}

.cell-ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.empty-cell {
  text-align: center !important;
  color: var(--textSecondary);
  padding: 20px 12px !important;
}

.type-badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 12px;
  white-space: nowrap;
}

.type-visit {
  background: rgb(6 167 255 / 12%);
  color: #0b7bd1;
}

.type-download {
  background: rgb(40 180 99 / 14%);
  color: #1d8a4b;
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin-top: 12px;
  font-size: 13px;
  color: var(--textSecondary);
}

.spin {
  animation: visit-stats-spin 1s linear infinite;
}

@keyframes visit-stats-spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

@media (width <= 900px) {
  .visit-stats-columns {
    grid-template-columns: 1fr;
  }
}

@media (width <= 720px) {
  .visit-stats {
    padding: 0 0 2rem;
  }

  .visit-stats-summary {
    grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  }

  .summary-card {
    padding: 12px;
    gap: 8px;
  }

  .summary-icon {
    width: 30px;
    height: 30px;
    font-size: 17px;
  }

  .summary-value {
    font-size: 20px;
  }

  .records-table .col-time { width: 132px; }
  .records-table .col-ip { width: 96px; }
  .records-table .col-location { width: 100px; }
  .records-table .col-source { width: 90px; }
  .records-table .col-type { width: 54px; }
  .stats-table th,
  .stats-table td {
    padding: 8px;
  }
}
</style>
