<template>
  <div class="card-title">
    <h2>{{ $t("settings.systemAdmin") }}</h2>
  </div>
  <div class="card-content">
    <div class="settings-items">
      <SettingsButton class="item" :name="$t('settings.configViewerOpen')"
        :description="$t('settings.configViewerDescription')" @click="openConfigViewerPrompt" />
      <SettingsButton class="item" :name="$t('stats.openStats')"
        :description="$t('stats.openStatsDescription')" @click="openVisitStats" />
    </div>
  </div>
</template>

<script>
import { mutations } from "@/store";
import SettingsButton from "@/components/settings/SettingsButton.vue";

export default {
  name: "systemAdmin",
  components: {
    SettingsButton,
  },
  methods: {
    openConfigViewerPrompt() {
      mutations.showPrompt({
        name: "config-viewer",
        props: {
          title: this.$t("settings.configViewer"),
        },
      });
    },
    openVisitStats() {
      mutations.setActiveSettingsView("visitStats-main");
      void this.$router.push({ path: "/settings", hash: "#visitStats-main" });
    },
  },
};
</script>

<style scoped>
.card-content {
  margin-top: 1em;
}
</style>
