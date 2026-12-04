// Stylelint configuration of agent-proof for site stylesheets (principle 9,
// rules V-23 and V-24). Values come from design tokens through CSS custom
// properties; layout uses flow, flex and grid with logical properties.
//
// The tokens file is the one place where raw colours, sizes and z-index
// values are written; adjust `tokenFiles` to the repository layout.
//
// Needs stylelint, stylelint-declaration-strict-value and stylelint-use-logical.
const tokenFiles = ['**/tokens.css', '**/tokens/**/*.css', '**/_tokens.scss'];

/** @type {import('stylelint').Config} */
export default {
  plugins: ['stylelint-declaration-strict-value', 'stylelint-use-logical'],
  rules: {
    // V-23: specificity stays low, so a component can be restyled without a fight.
    'declaration-no-important': true,
    'selector-max-id': 0,
    'selector-max-specificity': '0,3,0',
    // V-23: colours, type sizes, weights, z-index and spacing come from tokens.
    'color-no-hex': true,
    'color-named': 'never',
    'scale-unlimited/declaration-strict-value': [
      ['/color$/', 'fill', 'stroke', 'font-size', 'font-weight', 'z-index', '/^(margin|padding)/', 'gap', 'row-gap', 'column-gap'],
      {
        ignoreValues: ['0', 'auto', 'inherit', 'initial', 'unset', 'currentColor', 'currentcolor', 'transparent', 'none', '1px', '/^-?var\\(/'],
        ignoreFunctions: false,
        disableFix: true,
      },
    ],
    'number-max-precision': 3,
    'unit-disallowed-list': ['pt', 'pc', 'cm', 'mm', 'in', 'q'],
    // V-24: logical properties, so the layout holds in right-to-left locales.
    'csstools/use-logical': ['always', { except: ['width', 'height', 'min-width', 'min-height', 'max-width', 'max-height'] }],
    // V-24: no floats for layout and no negative margins as nudges.
    'declaration-property-value-disallowed-list': {
      float: ['left', 'right'],
      '/^margin/': ['/^-\\d/', '/\\s-\\d/'],
      transform: ['/translate[XY]?\\(\\s*-?\\d+px/'],
    },
  },
  overrides: [
    {
      files: tokenFiles,
      rules: {
        'color-no-hex': null,
        'scale-unlimited/declaration-strict-value': null,
      },
    },
  ],
};
