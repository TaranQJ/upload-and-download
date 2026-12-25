<template>
  <div class="file-toolbar" role="toolbar" :aria-label="$t('files.toolbarLabel')">
    <div class="file-toolbar-actions">
      <button
        type="button"
        class="file-toolbar-btn file-toolbar-primary"
        :title="$t('files.toolbarUpload')"
        @click="openUpload"
      >
        <i class="material-symbols">upload</i>
        <span>{{ $t("files.toolbarUpload") }}</span>
      </button>
      <button
        type="button"
        class="file-toolbar-btn"
        :title="$t('files.toolbarNewFolder')"
        @click="openNewFolder"
      >
        <i class="material-symbols">create_new_folder</i>
        <span>{{ $t("files.toolbarNewFolder") }}</span>
      </button>
      <button
        type="button"
        class="file-toolbar-btn"
        :title="$t('files.toolbarNewFile')"
        @click="openNewFile"
      >
        <i class="material-symbols">note_add</i>
        <span>{{ $t("files.toolbarNewFile") }}</span>
      </button>
      <button
        type="button"
        class="file-toolbar-btn file-toolbar-more"
        :title="$t('files.toolbarMore')"
        :aria-label="$t('sidebar.fileActions')"
        data-testid="file-actions-button"
        @click="openMoreActions"
      >
        <i class="material-symbols">more_horiz</i>
        <span>{{ $t("files.toolbarMore") }}</span>
      </button>
    </div>
    <span data-testid="file-actions-ready" style="display: none;"></span>
  </div>
</template>

<script>
import { mutations, state } from "@/store";

export default {
  name: "FileToolbar",
  methods: {
    currentTarget() {
      return {
        targetPath: state.req?.path || "/",
        targetSource: state.req?.source || state.sources.current,
      };
    },
    openUpload() {
      mutations.closeHovers();
      mutations.showPrompt({
        name: "upload",
        props: this.currentTarget(),
      });
    },
    openNewFolder() {
      mutations.closeHovers();
      mutations.resetSelected();
      mutations.showPrompt({
        name: "newDir",
        props: { base: null },
      });
    },
    openNewFile() {
      mutations.closeHovers();
      mutations.resetSelected();
      const templates = Array.isArray(state.user?.newFileTemplate)
        ? state.user.newFileTemplate.filter((item) => typeof item === "string" && item.trim() !== "")
        : [];
      if (templates.length > 0) {
        mutations.showPrompt({
          name: "ContextMenu",
          props: { showCentered: true, createOnly: true, startNewFileTemplate: true },
        });
        return;
      }
      mutations.showPrompt({
        name: "newFile",
        props: { base: null },
      });
    },
    openMoreActions() {
      mutations.resetSelected();
      mutations.showPrompt({
        name: "ContextMenu",
        props: { showCentered: true, createOnly: true },
      });
    },
  },
};
</script>

<style scoped>
.file-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 2px 10px 10px;
}

.file-toolbar-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.file-toolbar-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  padding: 0 16px;
  border: 0;
  border-radius: 999px;
  background: var(--surfaceSecondary, #f4f6fa);
  color: var(--textPrimary, #1f2329);
  font-family: inherit;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color 0.15s ease, color 0.15s ease, box-shadow 0.15s ease;
}

.file-toolbar-btn .material-symbols {
  font-size: 18px;
  color: var(--primaryColor, #06a7ff);
}

.file-toolbar-btn:hover {
  background: color-mix(in srgb, var(--primaryColor, #06a7ff) 12%, var(--surfacePrimary, #fff));
  color: var(--primaryColor, #06a7ff);
}

.file-toolbar-primary {
  padding: 0 20px;
  background: linear-gradient(90deg, #2cabff, #06a7ff);
  color: #fff;
  box-shadow: 0 4px 10px rgb(6 167 255 / 22%);
}

.file-toolbar-primary .material-symbols {
  color: #fff;
}

.file-toolbar-primary:hover {
  background: linear-gradient(90deg, #1ea1fb, #0098ee);
  color: #fff;
  box-shadow: 0 6px 14px rgb(6 167 255 / 30%);
}

.file-toolbar-more {
  padding: 0 12px;
  background: transparent;
  color: var(--textSecondary, #86909c);
}

.file-toolbar-more .material-symbols {
  color: inherit;
}

.file-toolbar-more:hover {
  background: var(--surfaceSecondary, #f4f6fa);
  color: var(--textPrimary, #1f2329);
}

@media (width <= 720px) {
  .file-toolbar {
    align-items: flex-start;
    padding: 2px 6px 8px;
  }

  .file-toolbar-actions {
    gap: 6px;
  }

  .file-toolbar-btn {
    height: 32px;
    padding: 0 12px;
    font-size: 13px;
  }

  .file-toolbar-primary {
    padding: 0 14px;
  }
}
</style>
