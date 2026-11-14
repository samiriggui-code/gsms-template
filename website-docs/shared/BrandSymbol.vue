<script setup lang="ts">
// Symbole Global-IT-SS dessiné dans la page (et non en <img>) pour suivre le thème du site :
// le dégradé part de --wk-gold, la couleur principale, que shared/site-theme.ts remplace par celle
// du thème de l'espace. Sans thème, on retrouve le terracotta de symbol-claude.svg.
// Tracés identiques à public/docs/_home/brand-gis/symbol-claude.svg.
import { useId } from 'vue'

const gradientId = `gis-symbol-${useId()}`
</script>

<template>
  <svg xmlns="http://www.w3.org/2000/svg" viewBox="24.700010299682617 105.20000457763672 700.8999633789062 539.7000122070312" aria-hidden="true" focusable="false">
    <linearGradient :id="gradientId" gradientUnits="userSpaceOnUse" x1="222.9023" y1="744.2182" x2="490.6927" y2="151.1254">
      <stop offset="0" style="stop-color: color-mix(in oklab, var(--wk-gold, #c96442) 75%, #000)" />
      <stop offset="1" style="stop-color: color-mix(in oklab, var(--wk-gold, #c96442) 60%, #fff)" />
    </linearGradient>
    <path d="M622.5,301.1c-3.1-30.4-16.7-58.5-38.8-79.9c-24.3-23.4-56.2-36.3-89.9-36.3c-19.3,0-38.3,4.3-55.6,12.5   c-14-26.1-34.4-48.2-59.5-64.3c-28.3-18.3-61.2-27.9-95-27.9c-96.7,0-175.3,78.7-175.3,175.3c0,7.6,0.5,15.2,1.5,22.7   c-20.4,4.1-39.3,14.2-54.1,29c-20.1,20.1-31.1,46.8-31.1,75.2c0,58.6,47.7,106.3,106.3,106.3h50.6v-17.5h-50.6   c-49,0-88.8-39.8-88.8-88.8c0-23.7,9.2-46,26-62.8c14.2-14.2,32.9-23.2,52.7-25.4c2.4-0.3,4.6-1.5,6.1-3.5c1.4-1.9,2-4.4,1.6-6.8   c-1.7-9.3-2.6-18.9-2.6-28.4c0-87,70.8-157.8,157.8-157.8c60.7,0,116.7,35.5,142.7,90.4c1,2.2,3,3.9,5.3,4.6c2.3,0.7,4.8,0.5,7-0.7   c16.7-9.5,35.7-14.5,55.1-14.5c60.5,0,109.6,47.3,111.9,107.8c0.2,4.7,4,8.4,8.7,8.4h4.8c49,0,88.8,39.8,88.8,88.8   c0,23.7-9.2,46-26,62.8c-16.8,16.8-39.1,26-62.8,26h-50.6v17.5h50.6c28.4,0,55.1-11.1,75.2-31.1c20.1-20.1,31.1-46.8,31.1-75.2   C725.4,349.9,679.6,302.9,622.5,301.1z M502.4,547.6V409h-35.7v-16.7h0.1V283.9h-16.7v53.6h-16.7v-53.6h-16.7v53.6H400v-53.6h-16.7   v53.6h-16.7v-53.6H350v53.6h-16.7v-53.6h-16.7v53.6h-16.7v-53.6h-16.7V409h-35.6v138.6h31.7v31.7H311v-31.7h31.7v-31.7h31.7v31.7   h-31.7v31.7h32.7v-31.7h31.7v31.7h63.5v-31.7H502.4z M454.8,547.6h-31.7v-31.7h31.7V547.6z M502.4,579.3v31.7h-31.7v-31.7h0v0   L502.4,579.3L502.4,579.3L502.4,579.3z M375.5,579.3h31.7v0.1h0v31.7h-31.7L375.5,579.3L375.5,579.3L375.5,579.3z M326.9,613.2   h31.7v31.7h-31.7V613.2z M247.6,587h31.7v31.7h-31.7V587z M470.7,579.3h31.7v31.8h-31.7V579.3z" :style="{ fill: `url(#${gradientId})` }" />
    <path d="M466.7,409v-16.7h0.1V283.9h-16.7v53.6h-16.7v-53.6h-16.7v53.6H400v-53.6h-16.7v53.6H375v210.1h32.2v31.7h63.5   v-31.7h31.7V409H466.7z M454.8,547.6h-31.7v-31.7h31.7V547.6z" style="opacity: 0.2; fill: #ffffff" />
  </svg>
</template>
