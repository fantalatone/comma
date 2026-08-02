<script lang="ts" setup>
import { ref } from "vue";
import { OpenProject, RetrieveProjects } from "./wails/wailsjs/go/api/API";

const projects = ref([] as string[]);
RetrieveProjects().then(list => {
    list.forEach(project => projects.value.push(project));
})

async function openProjectWrapper(project: string) {
    await OpenProject(project);
}
</script>

<template>
    <h2>comma</h2>

    <ul>
        <li v-for="project in projects">
            {{ project }} <button @click="() => openProjectWrapper(project)">Open Project</button>
        </li>
    </ul>
</template>

<style>
</style>
