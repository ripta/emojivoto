const path = require('path');

// The web server ships whatever this builds, so production is the default.
const mode = process.env.NODE_ENV === 'development' ? 'development' : 'production';

module.exports = {
  mode,
  entry: './js/index.js',
  output: {
    path: path.resolve(__dirname, 'dist'),
    publicPath: 'dist/',
    filename: 'index_bundle.js',
    clean: true,
  },
  // devtool: 'inline-cheap-source-map', // uncomment for nicer logging, makes dev slower
  // React and the router alone are just over webpack's 244 KiB hint.
  performance: { maxAssetSize: 512 * 1024, maxEntrypointSize: 512 * 1024 },
  resolve: {
    extensions: ['.js', '.jsx'],
  },
  module: {
    rules: [
      {
        test: /\.jsx?$/,
        exclude: /node_modules/,
        loader: 'babel-loader',
        options: {
          // Set here, not in a .babelrc, so the JSX runtime follows the
          // webpack mode. Babel would go by NODE_ENV, which is usually unset.
          presets: [
            '@babel/preset-env',
            ['@babel/preset-react', { development: mode === 'development' }],
          ],
        },
      },
      {
        test: /\.css$/,
        use: [
          'style-loader',
          { loader: 'css-loader', options: { importLoaders: 1 } },
          'postcss-loader',
        ],
      },
      {
        test: /\.(png|jpg|gif|eot|svg|ttf|woff|woff2)$/,
        type: 'asset/resource',
      },
    ],
  },
};
